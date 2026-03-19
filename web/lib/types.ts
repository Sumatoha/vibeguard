// Ingest payload from CLI
export interface IngestPayload {
  events: IngestEvent[];
}

export interface IngestEvent {
  timestamp: string;
  type: "prompt" | "tool" | "error" | "system";
  content: string;
  tool_name?: string;
  tool_args?: string;
  tokens_in: number;
  tokens_out: number;
  cost_usd: number;
  session_id: string;
}

// Dashboard types
export interface SessionWithEvents {
  id: string;
  projectId: string;
  createdAt: Date;
  events: EventRecord[];
}

export interface EventRecord {
  id: string;
  sessionId: string;
  type: string;
  content: string | null;
  toolName: string | null;
  toolArgs: string | null;
  tokensIn: number;
  tokensOut: number;
  costUsd: number;
  metadata: Record<string, unknown> | null;
  timestamp: Date;
  createdAt: Date;
}

// Cost breakdown
export interface CostBreakdown {
  totalCost: number;
  promptCost: number;
  toolCost: number;
  eventCount: number;
  tokensIn: number;
  tokensOut: number;
}
