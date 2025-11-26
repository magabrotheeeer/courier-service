package logger_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
)

func TestParseLevel_Table(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in   string
		want string
	}{
		{"debug", "DEBUG"},
		{"DeBuG", "DEBUG"},
		{"info", "INFO"},
		{"warn", "WARN"},
		{"warning", "WARN"},
		{"error", "ERROR"},
		{"unknown", "INFO"}, 
		{"", "INFO"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()
			lvl := logger.ParseLevel(tc.in)
			var buf bytes.Buffer
			log := logger.New(tc.in, &buf)

			switch strings.ToUpper(tc.in) {
			case "DEBUG", "DEBuG":
				log.Debug("probe")
			case "INFO", "":
				log.Info("probe")
			case "WARN", "WARNING":
				log.Warn("probe")
			case "ERROR":
				log.Error("probe")
			default:
				log.Info("probe")
			}

			got := buf.String()
			if !strings.Contains(got, "level="+tc.want) {
				t.Fatalf("ParseLevel(%q) -> %v; log line=%q, want level=%s",
					tc.in, lvl, got, tc.want)
			}
		})
	}
}

func TestNew_WritesToProvidedWriter(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	log := logger.New("debug", &buf)

	log.Debug("hello", "k", 1)

	out := buf.String()
	if !strings.Contains(out, "level=DEBUG") {
		t.Fatalf("expected DEBUG level in output, got: %q", out)
	}
	if !strings.Contains(out, "msg=hello") {
		t.Fatalf("expected message in output, got: %q", out)
	}
	if !strings.Contains(out, "k=1") {
		t.Fatalf("expected field k=1 in output, got: %q", out)
	}
}

func TestNew_RespectsLevel_Filtering(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	log := logger.New("error", &buf)

	log.Debug("debug-should-be-filtered")
	log.Info("info-should-be-filtered")
	log.Warn("warn-should-be-filtered")
	log.Error("only-this-should-pass")

	out := buf.String()
	if strings.Contains(out, "debug-should-be-filtered") ||
		strings.Contains(out, "info-should-be-filtered") ||
		strings.Contains(out, "warn-should-be-filtered") {
		t.Fatalf("messages below ERROR leaked into output: %q", out)
	}
	if !strings.Contains(out, "only-this-should-pass") || !strings.Contains(out, "level=ERROR") {
		t.Fatalf("expected ERROR message in output, got: %q", out)
	}
}

func TestNew_NilWriter_DoesNotPanic(t *testing.T) {
	t.Parallel()

	log := logger.New("info", nil)
	log.Info("probe")
}
