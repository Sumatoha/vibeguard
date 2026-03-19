import { NextResponse } from "next/server";
import { prisma } from "@/lib/db";

export async function GET(request: Request) {
  const url = new URL(request.url);
  const projectId = url.searchParams.get("projectId");

  if (!projectId) {
    return NextResponse.json(
      { error: "Missing projectId query parameter" },
      { status: 400 }
    );
  }

  const sessions = await prisma.session.findMany({
    where: { projectId },
    orderBy: { createdAt: "desc" },
    take: 20,
    include: {
      _count: { select: { events: true } },
      events: {
        select: { costUsd: true },
      },
    },
  });

  const result = sessions.map((s) => ({
    id: s.id,
    createdAt: s.createdAt,
    eventCount: s._count.events,
    totalCost: s.events.reduce((sum, e) => sum + e.costUsd, 0),
  }));

  return NextResponse.json({ sessions: result });
}
