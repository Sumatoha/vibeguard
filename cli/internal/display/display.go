package display

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/vibeguard/cli/internal/db"
)

var (
	promptColor  = color.New(color.FgCyan, color.Bold)
	toolColor    = color.New(color.FgYellow)
	errorColor   = color.New(color.FgRed, color.Bold)
	systemColor  = color.New(color.FgHiBlack)
	costColor    = color.New(color.FgGreen)
	headerColor  = color.New(color.FgMagenta, color.Bold)
)

// ShowLogs renders a color-coded table of recent log entries.
func ShowLogs(entries []db.LogEntry) {
	if len(entries) == 0 {
		systemColor.Println("  No events recorded yet. Run `vibe` to start a monitored Claude session.")
		return
	}

	fmt.Println()
	headerColor.Println("  ⚡ VibeGuard — Session History")
	headerColor.Println("  " + strings.Repeat("─", 70))
	fmt.Println()

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"Time", "Type", "Content", "Tool", "Tokens", "Cost"})
	table.SetBorder(false)
	table.SetColumnSeparator("│")
	table.SetCenterSeparator("┼")
	table.SetRowSeparator("─")
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetColWidth(40)
	table.SetAutoWrapText(true)

	table.SetHeaderColor(
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgHiMagentaColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgHiMagentaColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgHiMagentaColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgHiMagentaColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgHiMagentaColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgHiMagentaColor},
	)

	var totalCost float64

	for _, e := range entries {
		ts := e.Timestamp.Local().Format("15:04:05")
		content := truncate(e.Content, 38)
		tool := e.ToolName
		tokens := fmt.Sprintf("%d/%d", e.TokensIn, e.TokensOut)
		cost := fmt.Sprintf("$%.4f", e.CostUSD)
		totalCost += e.CostUSD

		var typeColor tablewriter.Colors
		switch e.Type {
		case "prompt":
			typeColor = tablewriter.Colors{tablewriter.FgCyanColor, tablewriter.Bold}
		case "tool":
			typeColor = tablewriter.Colors{tablewriter.FgYellowColor}
		case "error":
			typeColor = tablewriter.Colors{tablewriter.FgRedColor, tablewriter.Bold}
		default:
			typeColor = tablewriter.Colors{tablewriter.FgHiBlackColor}
		}

		table.Rich(
			[]string{ts, e.Type, content, tool, tokens, cost},
			[]tablewriter.Colors{
				{tablewriter.FgHiBlackColor},
				typeColor,
				{},
				{tablewriter.FgYellowColor},
				{tablewriter.FgHiBlackColor},
				{tablewriter.FgGreenColor},
			},
		)
	}

	table.Render()

	fmt.Println()
	costColor.Printf("  Total Cost: $%.4f", totalCost)
	systemColor.Printf("  (%d events)\n\n", len(entries))
}

// ShowBanner prints the VibeGuard startup banner.
func ShowBanner(port int) {
	headerColor.Println()
	headerColor.Println("  ╔══════════════════════════════════════╗")
	headerColor.Println("  ║        ⚡ VibeGuard v0.1.0          ║")
	headerColor.Println("  ║   Claude Code Telemetry Monitor     ║")
	headerColor.Println("  ╚══════════════════════════════════════╝")
	fmt.Println()
	systemColor.Printf("  OTEL Collector: http://localhost:%d\n", port)
	systemColor.Println("  Local DB:       ~/.vibe/history.db")
	systemColor.Println("  View logs:      vibe log")
	fmt.Println()
	promptColor.Println("  Starting Claude Code session...")
	fmt.Println()
}

// ShowSessionSummary displays end-of-session stats.
func ShowSessionSummary(events int, totalCost float64, duration time.Duration) {
	fmt.Println()
	headerColor.Println("  ─── Session Summary ───")
	fmt.Println()
	systemColor.Printf("  Duration:   %s\n", formatDuration(duration))
	systemColor.Printf("  Events:     %d\n", events)
	costColor.Printf("  Total Cost: $%.4f\n", totalCost)
	fmt.Println()
}

func truncate(s string, maxLen int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.TrimSpace(s)
	if len(s) > maxLen {
		return s[:maxLen-1] + "…"
	}
	return s
}

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm %ds", int(d.Minutes()), int(d.Seconds())%60)
	}
	return fmt.Sprintf("%dh %dm", int(d.Hours()), int(d.Minutes())%60)
}
