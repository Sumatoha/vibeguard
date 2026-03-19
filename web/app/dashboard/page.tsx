import { prisma } from "@/lib/db";
import { LiveSession } from "./components/live-session";

export default async function DashboardPage({
  searchParams,
}: {
  searchParams: Promise<{ session?: string }>;
}) {
  const { session: sessionId } = await searchParams;

  // Get latest session if none specified
  const latestSession = sessionId
    ? { id: sessionId }
    : await prisma.session.findFirst({
        orderBy: { createdAt: "desc" },
        select: { id: true },
      });

  if (!latestSession) {
    return (
      <div
        style={{
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          minHeight: "100vh",
          padding: "2rem",
        }}
      >
        <div style={{ textAlign: "center" }}>
          <h1
            style={{
              fontSize: "1.5rem",
              fontWeight: 700,
              color: "#e5e5e5",
              marginBottom: "0.5rem",
            }}
          >
            No sessions yet
          </h1>
          <p style={{ color: "#71717a" }}>
            Start a monitored Claude session with{" "}
            <code
              style={{
                backgroundColor: "#27272a",
                padding: "2px 6px",
                borderRadius: "4px",
                fontFamily: "monospace",
              }}
            >
              vibe
            </code>{" "}
            to see data here.
          </p>
        </div>
      </div>
    );
  }

  return (
    <div style={{ padding: "1.5rem", maxWidth: "1400px", margin: "0 auto" }}>
      {/* Header */}
      <div
        style={{
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          marginBottom: "1.5rem",
          paddingBottom: "1rem",
          borderBottom: "1px solid #27272a",
        }}
      >
        <h1
          style={{
            fontSize: "1.5rem",
            fontWeight: 700,
            margin: 0,
            background: "linear-gradient(135deg, #a78bfa, #6366f1)",
            WebkitBackgroundClip: "text",
            WebkitTextFillColor: "transparent",
          }}
        >
          VibeGuard Dashboard
        </h1>
      </div>

      <LiveSession sessionId={latestSession.id} />
    </div>
  );
}
