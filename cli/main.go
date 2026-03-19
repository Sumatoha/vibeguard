package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/vibeguard/cli/internal/collector"
	"github.com/vibeguard/cli/internal/db"
	"github.com/vibeguard/cli/internal/display"
	"github.com/vibeguard/cli/internal/proxy"
	"github.com/vibeguard/cli/internal/sync"
)

const (
	defaultPort     = 4318
	defaultEndpoint = "https://your-api.com/api/ingest"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "log" {
		runLog()
		return
	}

	runProxy()
}

func runLog() {
	store, err := db.Open()
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer store.Close()

	entries, err := store.RecentLogs(20)
	if err != nil {
		log.Fatalf("Failed to fetch logs: %v", err)
	}

	display.ShowLogs(entries)
}

func runProxy() {
	// 1. Open local database
	store, err := db.Open()
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer store.Close()

	// 2. Start OTEL collector
	coll := collector.New(defaultPort)
	if err := coll.Start(); err != nil {
		log.Fatalf("Failed to start collector: %v", err)
	}
	defer coll.Stop()

	// 3. Start cloud sync (if API key is set)
	apiKey := os.Getenv("VIBE_API_KEY")
	endpoint := os.Getenv("VIBE_ENDPOINT")
	if endpoint == "" {
		endpoint = defaultEndpoint
	}

	var cloudSync *sync.CloudSync
	if apiKey != "" {
		cloudSync = sync.New(store, endpoint, apiKey)
		cloudSync.Start()
		defer cloudSync.Stop()
	}

	// 4. Background goroutine: drain collector events into DB
	sessionID := fmt.Sprintf("session_%d", time.Now().UnixMilli())
	store.EnsureSession(sessionID)
	eventCount := 0

	go func() {
		for evt := range coll.Events() {
			if evt.SessionID == "" {
				evt.SessionID = sessionID
			}
			if err := store.InsertEvent(evt); err != nil {
				log.Printf("[db] insert error: %v", err)
				continue
			}
			eventCount++
		}
	}()

	// 5. Show banner
	display.ShowBanner(defaultPort)

	// 6. Spawn claude as subprocess — blocks until claude exits
	startTime := time.Now()

	// Pass through all args after the program name (skip "log" subcommand handling above)
	claudeArgs := os.Args[1:]

	exitCode, err := proxy.Run(proxy.Config{
		OTELEndpoint: fmt.Sprintf("http://localhost:%d", defaultPort),
		OTELProtocol: "http/json",
		ExtraArgs:    claudeArgs,
	})

	duration := time.Since(startTime)

	if err != nil {
		log.Printf("Claude exited with error: %v", err)
	}

	// 7. Give collector a moment to drain remaining events
	time.Sleep(500 * time.Millisecond)

	// 8. Show session summary
	totalCost, _ := store.SessionCost(sessionID)
	display.ShowSessionSummary(eventCount, totalCost, duration)

	os.Exit(exitCode)
}
