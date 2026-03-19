package proxy

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
)

// Config holds configuration for the Claude subprocess.
type Config struct {
	OTELEndpoint string
	OTELProtocol string
	ExtraArgs    []string
}

// Run spawns `claude` as a subprocess with OTEL env vars set,
// piping all I/O directly to the user's terminal for zero-latency interaction.
func Run(cfg Config) (int, error) {
	args := cfg.ExtraArgs

	cmd := exec.Command("claude", args...)

	// Inherit the user's terminal directly — zero-latency passthrough
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Set OTEL environment variables on top of the current env
	cmd.Env = buildEnv(cfg)

	// Forward signals to the child process
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	if err := cmd.Start(); err != nil {
		return 1, fmt.Errorf("start claude: %w", err)
	}

	// Forward signals in background
	go func() {
		for sig := range sigCh {
			if cmd.Process != nil {
				cmd.Process.Signal(sig)
			}
		}
	}()

	err := cmd.Wait()
	signal.Stop(sigCh)
	close(sigCh)

	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode(), nil
		}
		return 1, fmt.Errorf("wait claude: %w", err)
	}

	return 0, nil
}

func buildEnv(cfg Config) []string {
	env := os.Environ()

	// OTEL configuration for Claude Code telemetry
	otelVars := map[string]string{
		"CLAUDE_CODE_ENABLE_TELEMETRY":  "1",
		"OTEL_EXPORTER_OTLP_ENDPOINT":  cfg.OTELEndpoint,
		"OTEL_EXPORTER_OTLP_PROTOCOL":  cfg.OTELProtocol,
		"OTEL_TRACES_EXPORTER":         "otlp",
		"OTEL_LOGS_EXPORTER":           "otlp",
	}

	// Append OTEL vars (they override any existing ones since env lookup is last-wins)
	for k, v := range otelVars {
		env = append(env, fmt.Sprintf("%s=%s", k, v))
	}

	return env
}
