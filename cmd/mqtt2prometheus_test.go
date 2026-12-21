package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"go.uber.org/zap/zapcore"
)

func TestWebLogger(t *testing.T) {
	for _, encoding := range []string{"console", "json"} {
		for _, threshold := range []zapcore.Level{
			zapcore.DebugLevel, zapcore.InfoLevel, zapcore.WarnLevel,
			zapcore.ErrorLevel, zapcore.DPanicLevel, zapcore.PanicLevel, zapcore.FatalLevel,
		} {
			t.Run(encoding+"/"+threshold.String(), func(t *testing.T) {
				var output bytes.Buffer
				logger := newWebLogger(&output, threshold, encoding)
				for _, level := range []slog.Level{
					slog.LevelDebug, slog.LevelInfo, slog.LevelWarn, slog.LevelError,
				} {
					logger.Log(t.Context(), level, level.String())
				}

				for _, level := range []zapcore.Level{
					zapcore.DebugLevel, zapcore.InfoLevel, zapcore.WarnLevel, zapcore.ErrorLevel,
				} {
					want := level >= threshold
					got := strings.Contains(output.String(), `msg=`+strings.ToUpper(level.String())) ||
						strings.Contains(output.String(), `"msg":"`+strings.ToUpper(level.String())+`"`)
					if got != want {
						t.Errorf("level %s logged = %t, want %t; output: %s", level, got, want, output.String())
					}
				}
				if encoding == "json" {
					for _, line := range bytes.Split(bytes.TrimSpace(output.Bytes()), []byte("\n")) {
						if len(line) > 0 && !json.Valid(line) {
							t.Errorf("invalid JSON log: %s", line)
						}
					}
				} else if output.Len() > 0 && json.Valid(bytes.TrimSpace(output.Bytes())) {
					t.Errorf("console output is JSON: %s", output.String())
				}
			})
		}
	}
}
