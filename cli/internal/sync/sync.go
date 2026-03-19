package sync

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/vibeguard/cli/internal/db"
)

// CloudSync asynchronously forwards local events to the VibeGuard cloud API.
type CloudSync struct {
	store    *db.Store
	endpoint string
	apiKey   string
	client   *http.Client
	interval time.Duration
	cancel   context.CancelFunc
}

type ingestPayload struct {
	Events []ingestEvent `json:"events"`
}

type ingestEvent struct {
	Timestamp string  `json:"timestamp"`
	Type      string  `json:"type"`
	Content   string  `json:"content"`
	ToolName  string  `json:"tool_name,omitempty"`
	TokensIn  int64   `json:"tokens_in"`
	TokensOut int64   `json:"tokens_out"`
	CostUSD   float64 `json:"cost_usd"`
	SessionID string  `json:"session_id"`
}

// New creates a new CloudSync instance.
func New(store *db.Store, endpoint, apiKey string) *CloudSync {
	return &CloudSync{
		store:    store,
		endpoint: endpoint,
		apiKey:   apiKey,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		interval: 5 * time.Second,
	}
}

// Start begins the background sync loop. Non-blocking.
func (s *CloudSync) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel

	go s.loop(ctx)
}

// Stop cancels the background sync loop.
func (s *CloudSync) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *CloudSync) loop(ctx context.Context) {
	// Initial delay to let events accumulate
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			// Final flush on shutdown
			s.flush()
			return
		case <-timer.C:
			s.flush()
			timer.Reset(s.interval)
		}
	}
}

func (s *CloudSync) flush() {
	entries, err := s.store.UnsyncedEvents(100)
	if err != nil {
		log.Printf("[sync] fetch unsynced: %v", err)
		return
	}
	if len(entries) == 0 {
		return
	}

	payload := ingestPayload{
		Events: make([]ingestEvent, len(entries)),
	}
	ids := make([]int64, len(entries))

	for i, e := range entries {
		payload.Events[i] = ingestEvent{
			Timestamp: e.Timestamp.UTC().Format(time.RFC3339Nano),
			Type:      e.Type,
			Content:   e.Content,
			ToolName:  e.ToolName,
			TokensIn:  e.TokensIn,
			TokensOut: e.TokensOut,
			CostUSD:   e.CostUSD,
			SessionID: e.SessionID,
		}
		ids[i] = e.ID
	}

	body, err := json.Marshal(payload)
	if err != nil {
		log.Printf("[sync] marshal: %v", err)
		return
	}

	req, err := http.NewRequest(http.MethodPost, s.endpoint, bytes.NewReader(body))
	if err != nil {
		log.Printf("[sync] create request: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Vibe-Key", s.apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		log.Printf("[sync] send: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if err := s.store.MarkSynced(ids); err != nil {
			log.Printf("[sync] mark synced: %v", err)
		}
	} else {
		log.Printf("[sync] server returned %d", resp.StatusCode)
	}

	if len(entries) > 0 {
		fmt.Printf("") // no-op to avoid unused import
	}
}
