"use client";

import type { EventRecord } from "@/lib/types";

interface EventCardProps {
  event: EventRecord;
}

const typeColors: Record<string, { bg: string; fg: string; label: string }> = {
  prompt: { bg: "#1e1b4b", fg: "#a78bfa", label: "PROMPT" },
  tool: { bg: "#1c1917", fg: "#fbbf24", label: "TOOL" },
  error: { bg: "#1c0a0a", fg: "#f87171", label: "ERROR" },
  system: { bg: "#111113", fg: "#71717a", label: "SYSTEM" },
};

export function EventCard({ event }: EventCardProps) {
  const style = typeColors[event.type] ?? typeColors.system;

  return (
    <div
      style={{
        border: "1px solid #27272a",
        borderRadius: "8px",
        padding: "1rem",
        backgroundColor: style.bg,
        marginBottom: "0.5rem",
      }}
    >
      {/* Header */}
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          marginBottom: "0.5rem",
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: "0.5rem" }}>
          <span
            style={{
              fontSize: "0.6875rem",
              fontWeight: 700,
              color: style.fg,
              backgroundColor: `${style.fg}20`,
              padding: "2px 8px",
              borderRadius: "4px",
              textTransform: "uppercase",
              letterSpacing: "0.05em",
            }}
          >
            {style.label}
          </span>
          {event.toolName && (
            <span
              style={{
                fontSize: "0.8125rem",
                fontWeight: 600,
                color: "#fbbf24",
                fontFamily: "monospace",
              }}
            >
              {event.toolName}
            </span>
          )}
        </div>
        <span
          style={{
            fontSize: "0.75rem",
            color: "#52525b",
            fontFamily: "monospace",
          }}
        >
          {new Date(event.timestamp).toLocaleTimeString()}
        </span>
      </div>

      {/* Content */}
      {event.content && (
        <div
          style={{
            fontSize: "0.875rem",
            color: "#d4d4d8",
            lineHeight: 1.5,
            whiteSpace: "pre-wrap",
            wordBreak: "break-word",
            maxHeight: "120px",
            overflow: "hidden",
          }}
        >
          {event.content}
        </div>
      )}

      {/* Tool arguments (inspector) */}
      {event.toolArgs && (
        <details style={{ marginTop: "0.5rem" }}>
          <summary
            style={{
              fontSize: "0.75rem",
              color: "#71717a",
              cursor: "pointer",
              userSelect: "none",
            }}
          >
            Arguments
          </summary>
          <pre
            style={{
              fontSize: "0.75rem",
              color: "#a1a1aa",
              backgroundColor: "#0a0a0a",
              padding: "0.5rem",
              borderRadius: "4px",
              overflow: "auto",
              maxHeight: "200px",
              marginTop: "0.25rem",
              fontFamily: "monospace",
            }}
          >
            {formatArgs(event.toolArgs)}
          </pre>
        </details>
      )}

      {/* Footer: tokens + cost */}
      {(event.tokensIn > 0 || event.tokensOut > 0 || event.costUsd > 0) && (
        <div
          style={{
            display: "flex",
            gap: "1rem",
            marginTop: "0.5rem",
            fontSize: "0.75rem",
            color: "#52525b",
            fontFamily: "monospace",
          }}
        >
          {event.tokensIn > 0 && <span>in:{event.tokensIn.toLocaleString()}</span>}
          {event.tokensOut > 0 && (
            <span>out:{event.tokensOut.toLocaleString()}</span>
          )}
          {event.costUsd > 0 && (
            <span style={{ color: "#22c55e" }}>
              ${event.costUsd.toFixed(4)}
            </span>
          )}
        </div>
      )}
    </div>
  );
}

function formatArgs(args: string): string {
  try {
    return JSON.stringify(JSON.parse(args), null, 2);
  } catch {
    return args;
  }
}
