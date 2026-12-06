package api

import (
	"example.com/clean/internal/platform/logger"
	"example.com/clean/internal/services/user"
)

func Serve(_ user.Service) { logger.New().Info("serve") }
