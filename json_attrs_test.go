package shandler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"testing"

	handler "disorder.dev/shandler"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type secretToken string

func (secretToken) LogValue() slog.Value { return slog.StringValue("redacted") }

func TestJSONWritesErrorsGroupsAndLogValuersAsReadableValues(t *testing.T) {
	var out bytes.Buffer
	logger := slog.New(handler.NewHandler(handler.WithStdOut(&out), handler.WithStdErr(&out), handler.WithJSON())).
		With("cause", errors.New("from with"))

	wrapped := fmt.Errorf("open config: %w", errors.New("permission denied"))
	logger.Error("failed",
		"error", wrapped,
		slog.Group("request", slog.Any("error", wrapped), slog.Int("attempt", 2), slog.Group("inner", "token", secretToken("s3cret"))),
		"token", secretToken("s3cret"),
	)

	var record struct {
		Attrs map[string]any `json:"attrs"`
	}
	require.NoError(t, json.Unmarshal(out.Bytes(), &record), out.String())
	assert.Equal(t, map[string]any{
		"cause": "from with",
		"error": "open config: permission denied",
		"request": map[string]any{
			"error":   "open config: permission denied",
			"attempt": float64(2),
			"inner":   map[string]any{"token": "redacted"},
		},
		"token": "redacted",
	}, record.Attrs)
}

func TestTextWritesWrappedErrorsInGroupsAndResolvesLogValuers(t *testing.T) {
	var out bytes.Buffer
	logger := slog.New(handler.NewHandler(handler.WithStdOut(&out), handler.WithStdErr(&out)))

	wrapped := fmt.Errorf("open config: %w", errors.New("permission denied"))
	logger.Error("failed", slog.Group("request", slog.Any("error", wrapped)), "token", secretToken("s3cret"))

	assert.Contains(t, out.String(), "request=[error=open config: permission denied]")
	assert.Contains(t, out.String(), "token=redacted")
	assert.NotContains(t, out.String(), "s3cret")
}
