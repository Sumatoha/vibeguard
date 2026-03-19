import { NextResponse } from "next/server";
import { prisma } from "@/lib/db";

export async function GET(
  _request: Request,
  { params }: { params: Promise<{ sessionId: string }> }
) {
  const { sessionId } = await params;

  const events = await prisma.event.findMany({
    where: { sessionId },
    orderBy: { timestamp: "asc" },
  });

  const totalCost = events.reduce((sum, e) => sum + e.costUsd, 0);
  const totalTokensIn = events.reduce((sum, e) => sum + e.tokensIn, 0);
  const totalTokensOut = events.reduce((sum, e) => sum + e.tokensOut, 0);

  return NextResponse.json({
    events,
    summary: {
      totalCost,
      totalTokensIn,
      totalTokensOut,
      eventCount: events.length,
    },
  });
}
