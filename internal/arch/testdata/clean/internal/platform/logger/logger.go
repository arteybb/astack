package logger

import "log/slog"

type Logger interface{ Info(msg string, args ...any) }

func New() Logger { return slog.Default() }
