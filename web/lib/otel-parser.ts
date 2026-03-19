import type { IngestEvent } from "./types";

/**
 * Parses raw OTEL JSON export payloads into normalized IngestEvents.
 * Handles both the direct CLI format and raw OTLP log/trace formats.
 */

interface OTELKeyValue {
  key: string;
  value: OTELAnyValue;
}

interface OTELAnyValue {
  stringValue?: string;
  intValue?: string;
  doubleValue?: number;
  boolValue?: boolean;
  arrayValue?: { values: OTELAnyValue[] };
  kvlistValue?: { values: OTELKeyValue[] };
}

interface OTELLogRecord {
  timeUnixNano?: string;
  severityText?: string;
  body?: OTELAnyValue;
  attributes?: OTELKeyValue[];
}

interface OTELResourceLogs {
  resource?: { attributes?: OTELKeyValue[] };
  scopeLogs?: Array<{ logRecords?: OTELLogRecord[] }>;
}

interface OTELPayload {
  resourceLogs?: OTELResourceLogs[];
}

function extractValue(v: OTELAnyValue): unknown {
  if (v.stringValue !== undefined) return v.stringValue;
  if (v.intValue !== undefined) return v.intValue;
  if (v.doubleValue !== undefined) return v.doubleValue;
  if (v.boolValue !== undefined) return v.boolValue;
  if (v.arrayValue) return v.arrayValue.values.map(extractValue);
  if (v.kvlistValue) return flattenAttributes(v.kvlistValue.values);
  return null;
}

function flattenAttributes(
  attrs: OTELKeyValue[] | undefined
): Record<string, unknown> {
  const result: Record<string, unknown> = {};
  if (!attrs) return result;
  for (const kv of attrs) {
    result[kv.key] = extractValue(kv.value);
  }
  return result;
}

function parseNanoTimestamp(nanos: string | undefined): string {
  if (!nanos) return new Date().toISOString();
  const ns = BigInt(nanos);
  const ms = Number(ns / BigInt(1_000_000));
  return new Date(ms).toISOString();
}

function classifyEvent(
  attrs: Record<string, unknown>,
  content: string
): "prompt" | "tool" | "error" | "system" {
  if (attrs["tool.name"]) return "tool";
  if (attrs["gen_ai.prompt"] || attrs["user.message"]) return "prompt";
  if (
    attrs["llm.usage.prompt_tokens"] ||
    attrs["gen_ai.usage.input_tokens"]
  )
    return "prompt";
  if (attrs["error"]) return "error";
  return "system";
}

function toNumber(v: unknown): number {
  if (typeof v === "number") return v;
  if (typeof v === "string") return parseInt(v, 10) || 0;
  return 0;
}

function estimateCost(tokensIn: number, tokensOut: number): number {
  const inputRate = 3.0 / 1_000_000;
  const outputRate = 15.0 / 1_000_000;
  return tokensIn * inputRate + tokensOut * outputRate;
}

/**
 * Parse raw OTLP JSON log payload into IngestEvents.
 */
export function parseOTELLogs(payload: OTELPayload): IngestEvent[] {
  const events: IngestEvent[] = [];

  for (const rl of payload.resourceLogs ?? []) {
    const resourceAttrs = flattenAttributes(rl.resource?.attributes);

    for (const sl of rl.scopeLogs ?? []) {
      for (const lr of sl.logRecords ?? []) {
        const attrs = flattenAttributes(lr.attributes);

        const body = lr.body?.stringValue ?? "";
        const type = classifyEvent(attrs, body);

        const tokensIn =
          toNumber(attrs["llm.usage.prompt_tokens"]) ||
          toNumber(attrs["gen_ai.usage.input_tokens"]);
        const tokensOut =
          toNumber(attrs["llm.usage.completion_tokens"]) ||
          toNumber(attrs["gen_ai.usage.output_tokens"]);

        const sessionId =
          String(resourceAttrs["session.id"] ?? attrs["session.id"] ?? "unknown");

        events.push({
          timestamp: parseNanoTimestamp(lr.timeUnixNano),
          type,
          content: body,
          tool_name: attrs["tool.name"] ? String(attrs["tool.name"]) : undefined,
          tool_args: attrs["tool.arguments"]
            ? String(attrs["tool.arguments"])
            : undefined,
          tokens_in: tokensIn,
          tokens_out: tokensOut,
          cost_usd: estimateCost(tokensIn, tokensOut),
          session_id: sessionId,
        });
      }
    }
  }

  return events;
}

/**
 * Validates and normalizes events from the CLI's direct format.
 */
export function normalizeCliEvents(
  events: IngestEvent[]
): IngestEvent[] {
  return events.map((e) => ({
    timestamp: e.timestamp || new Date().toISOString(),
    type: e.type || "system",
    content: e.content || "",
    tool_name: e.tool_name,
    tool_args: e.tool_args,
    tokens_in: e.tokens_in || 0,
    tokens_out: e.tokens_out || 0,
    cost_usd: e.cost_usd || estimateCost(e.tokens_in || 0, e.tokens_out || 0),
    session_id: e.session_id || "unknown",
  }));
}
