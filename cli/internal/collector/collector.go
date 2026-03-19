package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

// OTELLog represents a parsed OTEL log record with extracted fields.
type OTELLog struct {
	Timestamp  time.Time
	Body       string
	Attributes map[string]any
	Resource   map[string]any
	SeverityText string
}

// Event represents a processed telemetry event ready for storage.
type Event struct {
	Timestamp  time.Time
	Type       string // "prompt", "tool", "error", "system"
	Content    string
	ToolName   string
	ToolArgs   string
	TokensIn   int64
	TokensOut  int64
	CostUSD    float64
	Metadata   map[string]any
	SessionID  string
}

// Collector receives OTEL JSON payloads over HTTP and emits parsed Events.
type Collector struct {
	server   *http.Server
	events   chan Event
	mu       sync.RWMutex
	running  bool
}

// New creates a new Collector listening on the given port.
func New(port int) *Collector {
	c := &Collector{
		events: make(chan Event, 1024),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/logs", c.handleLogs)
	mux.HandleFunc("/v1/traces", c.handleTraces)
	mux.HandleFunc("/", c.handleCatchAll)

	c.server = &http.Server{
		Addr:         fmt.Sprintf("127.0.0.1:%d", port),
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	return c
}

// Events returns the channel of parsed events.
func (c *Collector) Events() <-chan Event {
	return c.events
}

// Start begins listening for OTEL payloads. Non-blocking.
func (c *Collector) Start() error {
	ln, err := net.Listen("tcp", c.server.Addr)
	if err != nil {
		return fmt.Errorf("collector listen: %w", err)
	}

	c.mu.Lock()
	c.running = true
	c.mu.Unlock()

	go func() {
		if err := c.server.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("[collector] server error: %v", err)
		}
	}()

	return nil
}

// Stop gracefully shuts down the collector.
func (c *Collector) Stop() error {
	c.mu.Lock()
	c.running = false
	c.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return c.server.Shutdown(ctx)
}

func (c *Collector) handleLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 10<<20)) // 10MB max
	defer r.Body.Close()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	events, err := parseLogs(body)
	if err != nil {
		log.Printf("[collector] parse error: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	for _, evt := range events {
		select {
		case c.events <- evt:
		default:
			log.Printf("[collector] event channel full, dropping event")
		}
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{}`))
}

func (c *Collector) handleTraces(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 10<<20))
	defer r.Body.Close()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	events, err := parseTraces(body)
	if err != nil {
		log.Printf("[collector] trace parse error: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	for _, evt := range events {
		select {
		case c.events <- evt:
		default:
			log.Printf("[collector] event channel full, dropping event")
		}
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{}`))
}

func (c *Collector) handleCatchAll(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		body, _ := io.ReadAll(io.LimitReader(r.Body, 10<<20))
		defer r.Body.Close()

		// Try logs format first, then traces
		if events, err := parseLogs(body); err == nil && len(events) > 0 {
			for _, evt := range events {
				select {
				case c.events <- evt:
				default:
				}
			}
		} else if events, err := parseTraces(body); err == nil && len(events) > 0 {
			for _, evt := range events {
				select {
				case c.events <- evt:
				default:
				}
			}
		}
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{}`))
}

// parseLogs parses OTLP JSON log export format.
// Structure: { resourceLogs: [{ resource: {...}, scopeLogs: [{ logRecords: [...] }] }] }
func parseLogs(data []byte) ([]Event, error) {
	var payload struct {
		ResourceLogs []struct {
			Resource struct {
				Attributes []otelKeyValue `json:"attributes"`
			} `json:"resource"`
			ScopeLogs []struct {
				LogRecords []struct {
					TimeUnixNano     string         `json:"timeUnixNano"`
					SeverityText     string         `json:"severityText"`
					Body             otelAnyValue   `json:"body"`
					Attributes       []otelKeyValue `json:"attributes"`
				} `json:"logRecords"`
			} `json:"scopeLogs"`
		} `json:"resourceLogs"`
	}

	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("unmarshal logs: %w", err)
	}

	var events []Event

	for _, rl := range payload.ResourceLogs {
		resourceAttrs := flattenAttributes(rl.Resource.Attributes)

		for _, sl := range rl.ScopeLogs {
			for _, lr := range sl.LogRecords {
				attrs := flattenAttributes(lr.Attributes)

				evt := Event{
					Timestamp: parseNanoTimestamp(lr.TimeUnixNano),
					Metadata:  make(map[string]any),
				}

				// Extract body text
				evt.Content = extractStringValue(lr.Body)

				// Classify event type from attributes
				evt.Type = classifyEvent(attrs, evt.Content)

				// Extract tool info
				if name, ok := attrs["tool.name"]; ok {
					evt.ToolName = fmt.Sprintf("%v", name)
				}
				if args, ok := attrs["tool.arguments"]; ok {
					evt.ToolArgs = fmt.Sprintf("%v", args)
				}

				// Extract token usage
				if v, ok := attrs["llm.usage.prompt_tokens"]; ok {
					evt.TokensIn = toInt64(v)
				}
				if v, ok := attrs["llm.usage.completion_tokens"]; ok {
					evt.TokensOut = toInt64(v)
				}
				if v, ok := attrs["gen_ai.usage.input_tokens"]; ok {
					evt.TokensIn = toInt64(v)
				}
				if v, ok := attrs["gen_ai.usage.output_tokens"]; ok {
					evt.TokensOut = toInt64(v)
				}

				// Calculate cost (Claude Sonnet 4.6 pricing as default)
				evt.CostUSD = estimateCost(evt.TokensIn, evt.TokensOut)

				// Extract session ID
				if sid, ok := resourceAttrs["session.id"]; ok {
					evt.SessionID = fmt.Sprintf("%v", sid)
				} else if sid, ok := attrs["session.id"]; ok {
					evt.SessionID = fmt.Sprintf("%v", sid)
				}

				// Store raw attributes as metadata
				for k, v := range attrs {
					evt.Metadata[k] = v
				}

				events = append(events, evt)
			}
		}
	}

	return events, nil
}

// parseTraces parses OTLP JSON trace export format.
func parseTraces(data []byte) ([]Event, error) {
	var payload struct {
		ResourceSpans []struct {
			Resource struct {
				Attributes []otelKeyValue `json:"attributes"`
			} `json:"resource"`
			ScopeSpans []struct {
				Spans []struct {
					TraceID      string         `json:"traceId"`
					SpanID       string         `json:"spanId"`
					Name         string         `json:"name"`
					Kind         int            `json:"kind"`
					StartTimeNano string        `json:"startTimeUnixNano"`
					EndTimeNano  string         `json:"endTimeUnixNano"`
					Attributes   []otelKeyValue `json:"attributes"`
					Status       struct {
						Code    int    `json:"code"`
						Message string `json:"message"`
					} `json:"status"`
				} `json:"spans"`
			} `json:"scopeSpans"`
		} `json:"resourceSpans"`
	}

	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("unmarshal traces: %w", err)
	}

	var events []Event

	for _, rs := range payload.ResourceSpans {
		resourceAttrs := flattenAttributes(rs.Resource.Attributes)

		for _, ss := range rs.ScopeSpans {
			for _, span := range ss.Spans {
				attrs := flattenAttributes(span.Attributes)

				evt := Event{
					Timestamp: parseNanoTimestamp(span.StartTimeNano),
					Content:   span.Name,
					Metadata:  make(map[string]any),
				}

				evt.Type = classifyEvent(attrs, span.Name)

				if name, ok := attrs["tool.name"]; ok {
					evt.ToolName = fmt.Sprintf("%v", name)
					evt.Type = "tool"
				}
				if args, ok := attrs["tool.arguments"]; ok {
					evt.ToolArgs = fmt.Sprintf("%v", args)
				}

				if v, ok := attrs["llm.usage.prompt_tokens"]; ok {
					evt.TokensIn = toInt64(v)
				}
				if v, ok := attrs["llm.usage.completion_tokens"]; ok {
					evt.TokensOut = toInt64(v)
				}
				if v, ok := attrs["gen_ai.usage.input_tokens"]; ok {
					evt.TokensIn = toInt64(v)
				}
				if v, ok := attrs["gen_ai.usage.output_tokens"]; ok {
					evt.TokensOut = toInt64(v)
				}

				evt.CostUSD = estimateCost(evt.TokensIn, evt.TokensOut)

				if sid, ok := resourceAttrs["session.id"]; ok {
					evt.SessionID = fmt.Sprintf("%v", sid)
				}

				for k, v := range attrs {
					evt.Metadata[k] = v
				}
				evt.Metadata["trace_id"] = span.TraceID
				evt.Metadata["span_id"] = span.SpanID

				events = append(events, evt)
			}
		}
	}

	return events, nil
}

// OTEL key-value types

type otelAnyValue struct {
	StringValue *string        `json:"stringValue,omitempty"`
	IntValue    *string        `json:"intValue,omitempty"`
	DoubleValue *float64       `json:"doubleValue,omitempty"`
	BoolValue   *bool          `json:"boolValue,omitempty"`
	ArrayValue  *otelArrayValue `json:"arrayValue,omitempty"`
	KvlistValue *otelKvList    `json:"kvlistValue,omitempty"`
}

type otelArrayValue struct {
	Values []otelAnyValue `json:"values"`
}

type otelKvList struct {
	Values []otelKeyValue `json:"values"`
}

type otelKeyValue struct {
	Key   string       `json:"key"`
	Value otelAnyValue `json:"value"`
}

func extractStringValue(v otelAnyValue) string {
	if v.StringValue != nil {
		return *v.StringValue
	}
	if v.IntValue != nil {
		return *v.IntValue
	}
	if v.DoubleValue != nil {
		return fmt.Sprintf("%f", *v.DoubleValue)
	}
	if v.BoolValue != nil {
		return fmt.Sprintf("%t", *v.BoolValue)
	}
	return ""
}

func flattenAttributes(attrs []otelKeyValue) map[string]any {
	result := make(map[string]any, len(attrs))
	for _, kv := range attrs {
		result[kv.Key] = extractAnyValue(kv.Value)
	}
	return result
}

func extractAnyValue(v otelAnyValue) any {
	if v.StringValue != nil {
		return *v.StringValue
	}
	if v.IntValue != nil {
		return *v.IntValue
	}
	if v.DoubleValue != nil {
		return *v.DoubleValue
	}
	if v.BoolValue != nil {
		return *v.BoolValue
	}
	if v.ArrayValue != nil {
		arr := make([]any, len(v.ArrayValue.Values))
		for i, av := range v.ArrayValue.Values {
			arr[i] = extractAnyValue(av)
		}
		return arr
	}
	if v.KvlistValue != nil {
		return flattenAttributes(v.KvlistValue.Values)
	}
	return nil
}

func parseNanoTimestamp(nanos string) time.Time {
	if nanos == "" {
		return time.Now()
	}
	var n int64
	fmt.Sscanf(nanos, "%d", &n)
	if n == 0 {
		return time.Now()
	}
	return time.Unix(0, n)
}

func toInt64(v any) int64 {
	switch val := v.(type) {
	case float64:
		return int64(val)
	case string:
		var n int64
		fmt.Sscanf(val, "%d", &n)
		return n
	case int64:
		return val
	case int:
		return int64(val)
	default:
		return 0
	}
}

func classifyEvent(attrs map[string]any, content string) string {
	if _, ok := attrs["tool.name"]; ok {
		return "tool"
	}
	if _, ok := attrs["gen_ai.prompt"]; ok {
		return "prompt"
	}
	if _, ok := attrs["user.message"]; ok {
		return "prompt"
	}
	if _, ok := attrs["llm.usage.prompt_tokens"]; ok {
		return "prompt"
	}
	if _, ok := attrs["gen_ai.usage.input_tokens"]; ok {
		return "prompt"
	}
	if _, ok := attrs["error"]; ok {
		return "error"
	}
	return "system"
}

// estimateCost calculates approximate USD cost.
// Default pricing: Claude Sonnet 4.6 ($3/1M input, $15/1M output)
func estimateCost(tokensIn, tokensOut int64) float64 {
	inputCostPerMillion := 3.0
	outputCostPerMillion := 15.0
	cost := (float64(tokensIn) / 1_000_000.0 * inputCostPerMillion) +
		(float64(tokensOut) / 1_000_000.0 * outputCostPerMillion)
	return cost
}
