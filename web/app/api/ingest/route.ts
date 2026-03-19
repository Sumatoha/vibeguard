import { NextResponse } from "next/server";
import { prisma } from "@/lib/db";
import { parseOTELLogs, normalizeCliEvents } from "@/lib/otel-parser";
import type { IngestPayload } from "@/lib/types";

export async function POST(request: Request) {
  const start = Date.now();

  // Validate API key
  const apiKey = request.headers.get("X-Vibe-Key");
  if (!apiKey) {
    return NextResponse.json(
      { error: "Missing X-Vibe-Key header" },
      { status: 401 }
    );
  }

  const project = await prisma.project.findUnique({
    where: { apiKey },
  });

  if (!project) {
    return NextResponse.json(
      { error: "Invalid API key" },
      { status: 403 }
    );
  }

  let body: unknown;
  try {
    body = await request.json();
  } catch {
    return NextResponse.json(
      { error: "Invalid JSON body" },
      { status: 400 }
    );
  }

  // Determine format: CLI direct format or raw OTEL
  let events;
  if (isCliPayload(body)) {
    events = normalizeCliEvents((body as IngestPayload).events);
  } else {
    events = parseOTELLogs(body as Record<string, unknown>);
  }

  if (events.length === 0) {
    return NextResponse.json({ ingested: 0 });
  }

  // Group events by session
  const sessionMap = new Map<string, typeof events>();
  for (const evt of events) {
    const sid = evt.session_id;
    const existing = sessionMap.get(sid);
    if (existing) {
      existing.push(evt);
    } else {
      sessionMap.set(sid, [evt]);
    }
  }

  let totalIngested = 0;

  for (const [sessionId, sessionEvents] of sessionMap) {
    // Upsert session
    const session = await prisma.session.upsert({
      where: { id: sessionId },
      update: {},
      create: {
        id: sessionId,
        projectId: project.id,
      },
    });

    // Batch insert events
    await prisma.event.createMany({
      data: sessionEvents.map((evt) => ({
        sessionId: session.id,
        type: evt.type,
        content: evt.content || null,
        toolName: evt.tool_name || null,
        toolArgs: evt.tool_args || null,
        tokensIn: evt.tokens_in,
        tokensOut: evt.tokens_out,
        costUsd: evt.cost_usd,
        timestamp: new Date(evt.timestamp),
        metadata: {},
      })),
    });

    totalIngested += sessionEvents.length;
  }

  console.log(
    JSON.stringify({
      level: "info",
      msg: "ingest",
      projectId: project.id,
      events: totalIngested,
      ms: Date.now() - start,
    })
  );

  return NextResponse.json({ ingested: totalIngested });
}

function isCliPayload(body: unknown): body is IngestPayload {
  return (
    typeof body === "object" &&
    body !== null &&
    "events" in body &&
    Array.isArray((body as IngestPayload).events)
  );
}
