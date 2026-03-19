"use client";

import type { CostBreakdown } from "@/lib/types";

interface CostBreakdownCardProps {
  breakdown: CostBreakdown;
}

export function CostBreakdownCard({ breakdown }: CostBreakdownCardProps) {
  return (
    <div
      style={{
        border: "1px solid #27272a",
        borderRadius: "12px",
        padding: "1.5rem",
        backgroundColor: "#111113",
      }}
    >
      <h3
        style={{
          fontSize: "0.875rem",
          fontWeight: 600,
          color: "#a1a1aa",
          textTransform: "uppercase",
          letterSpacing: "0.05em",
          marginTop: 0,
          marginBottom: "1rem",
        }}
      >
        Cost Breakdown
      </h3>

      <div
        style={{
          fontSize: "2.5rem",
          fontWeight: 700,
          color: "#22c55e",
          marginBottom: "1rem",
          fontFamily: "monospace",
        }}
      >
        ${breakdown.totalCost.toFixed(4)}
      </div>

      <div
        style={{
          display: "grid",
          gridTemplateColumns: "1fr 1fr",
          gap: "1rem",
        }}
      >
        <StatItem label="Events" value={String(breakdown.eventCount)} />
        <StatItem
          label="Tokens In"
          value={breakdown.tokensIn.toLocaleString()}
        />
        <StatItem
          label="Tokens Out"
          value={breakdown.tokensOut.toLocaleString()}
        />
        <StatItem
          label="Prompt Cost"
          value={`$${breakdown.promptCost.toFixed(4)}`}
          color="#6366f1"
        />
      </div>
    </div>
  );
}

function StatItem({
  label,
  value,
  color = "#e5e5e5",
}: {
  label: string;
  value: string;
  color?: string;
}) {
  return (
    <div>
      <div
        style={{
          fontSize: "0.75rem",
          color: "#71717a",
          marginBottom: "0.25rem",
        }}
      >
        {label}
      </div>
      <div
        style={{
          fontSize: "1.125rem",
          fontWeight: 600,
          color,
          fontFamily: "monospace",
        }}
      >
        {value}
      </div>
    </div>
  );
}
