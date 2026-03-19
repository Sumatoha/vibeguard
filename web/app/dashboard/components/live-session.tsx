"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import type { EventRecord, CostBreakdown } from "@/lib/types";
import { EventCard } from "./event-card";
import { CostBreakdownCard } from "./cost-breakdown";

interface LiveSessionProps {
  sessionId: string;
}

export function LiveSession({ sessionId }: LiveSessionProps) {
  const [events, setEvents] = useState<EventRecord[]>([]);
  const [breakdown, setBreakdown] = useState<CostBreakdown>({
    totalCost: 0,
    promptCost: 0,
    toolCost: 0,
    eventCount: 0,
    tokensIn: 0,
    tokensOut: 0,
  });
  const [polling, setPolling] = useState(true);
  const bottomRef = useRef<HTMLDivElement>(null);

  const fetchEvents = useCallback(async () => {
    try {
      const res = await fetch(
        `/api/sessions/${encodeURIComponent(sessionId)}/events`
      );
      if (!res.ok) return;

      const data = await res.json();
      const newEvents: EventRecord[] = data.events;

      setEvents(newEvents);
      setBreakdown({
        totalCost: data.summary.totalCost,
        promptCost: newEvents
          .filter((e: EventRecord) => e.type === "prompt")
          .reduce((sum: number, e: EventRecord) => sum + e.costUsd, 0),
        toolCost: newEvents
          .filter((e: EventRecord) => e.type === "tool")
          .reduce((sum: number, e: EventRecord) => sum + e.costUsd, 0),
        eventCount: newEvents.length,
        tokensIn: data.summary.totalTokensIn,
        tokensOut: data.summary.totalTokensOut,
      });
    } catch (err) {
      console.error("Failed to fetch events:", err);
    }
  }, [sessionId]);

  useEffect(() => {
    fetchEvents();

    if (!polling) return;

    const interval = setInterval(fetchEvents, 2000);
    return () => clearInterval(interval);
  }, [fetchEvents, polling]);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [events.length]);

  return (
    <div
      style={{
        display: "grid",
        gridTemplateColumns: "1fr 320px",
        gap: "1.5rem",
        height: "calc(100vh - 120px)",
      }}
    >
      {/* Event stream */}
      <div
        style={{
          overflowY: "auto",
          paddingRight: "0.5rem",
        }}
      >
        <div
          style={{
            display: "flex",
            justifyContent: "space-between",
            alignItems: "center",
            marginBottom: "1rem",
          }}
        >
          <h2
            style={{
              fontSize: "1.125rem",
              fontWeight: 600,
              color: "#e5e5e5",
              margin: 0,
            }}
          >
            Session Events
          </h2>
          <button
            onClick={() => setPolling((p) => !p)}
            style={{
              padding: "0.375rem 0.75rem",
              fontSize: "0.75rem",
              fontWeight: 600,
              border: "1px solid #27272a",
              borderRadius: "6px",
              backgroundColor: polling ? "#22c55e20" : "#27272a",
              color: polling ? "#22c55e" : "#71717a",
              cursor: "pointer",
            }}
          >
            {polling ? "Live" : "Paused"}
          </button>
        </div>

        {events.length === 0 ? (
          <div
            style={{
              textAlign: "center",
              color: "#52525b",
              padding: "4rem 0",
            }}
          >
            Waiting for events...
          </div>
        ) : (
          events.map((event) => <EventCard key={event.id} event={event} />)
        )}
        <div ref={bottomRef} />
      </div>

      {/* Sidebar */}
      <div>
        <CostBreakdownCard breakdown={breakdown} />

        <div
          style={{
            marginTop: "1rem",
            border: "1px solid #27272a",
            borderRadius: "12px",
            padding: "1rem",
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
              marginBottom: "0.75rem",
            }}
          >
            Session Info
          </h3>
          <div
            style={{
              fontSize: "0.8125rem",
              color: "#71717a",
              fontFamily: "monospace",
              wordBreak: "break-all",
            }}
          >
            {sessionId}
          </div>
        </div>
      </div>
    </div>
  );
}
