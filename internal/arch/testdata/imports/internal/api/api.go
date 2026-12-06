package api

import (
	"log/slog"

	"example.com/imports/internal/server"
	"example.com/imports/internal/services/user/userimpl"
)

func Serve() { server.Run(); userimpl.Run(); slog.Info("serve") }
