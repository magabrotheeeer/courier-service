package logger_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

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

			var buf bytes.Buffer
			log := logger.New(tc.in, &buf)

			switch strings.ToUpper(tc.in) {
			case "DEBUG":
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

			out := buf.String()
			assert.Containsf(t, out, "level="+tc.want, "line=%q", out)
		})
	}
}

func TestNew_WritesToProvidedWriter(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	log := logger.New("debug", &buf)

	log.Debug("hello", "k", 1)

	out := buf.String()
	assert.Contains(t, out, "level=DEBUG")
	assert.Contains(t, out, "msg=hello")
	assert.Contains(t, out, "k=1")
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
	assert.NotContains(t, out, "debug-should-be-filtered")
	assert.NotContains(t, out, "info-should-be-filtered")
	assert.NotContains(t, out, "warn-should-be-filtered")
	assert.Contains(t, out, "only-this-should-pass")
	assert.Contains(t, out, "level=ERROR")
}

func TestNew_NilWriter_DoesNotPanic(t *testing.T) {
	t.Parallel()

	log := logger.New("info", nil)
	assert.NotPanics(t, func() {
		log.Info("probe")
	})
}
