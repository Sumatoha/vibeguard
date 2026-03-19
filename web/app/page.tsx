import Link from "next/link";

export default function Home() {
  return (
    <main
      style={{
        display: "flex",
        flexDirection: "column",
        alignItems: "center",
        justifyContent: "center",
        minHeight: "100vh",
        padding: "2rem",
      }}
    >
      <div style={{ textAlign: "center", maxWidth: "600px" }}>
        <h1
          style={{
            fontSize: "3rem",
            fontWeight: 700,
            marginBottom: "0.5rem",
            background: "linear-gradient(135deg, #a78bfa, #6366f1)",
            WebkitBackgroundClip: "text",
            WebkitTextFillColor: "transparent",
          }}
        >
          VibeGuard
        </h1>
        <p
          style={{
            fontSize: "1.25rem",
            color: "#a1a1aa",
            marginBottom: "2rem",
          }}
        >
          Professional telemetry for Claude Code sessions.
          <br />
          Monitor prompts, tool calls, and costs in real time.
        </p>
        <Link
          href="/dashboard"
          style={{
            display: "inline-block",
            padding: "0.75rem 2rem",
            backgroundColor: "#6366f1",
            color: "#fff",
            borderRadius: "8px",
            textDecoration: "none",
            fontWeight: 600,
            fontSize: "1rem",
            transition: "background-color 0.2s",
          }}
        >
          Open Dashboard
        </Link>
      </div>
    </main>
  );
}
