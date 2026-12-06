package server

import (
	"example.com/clean/internal/api"
	"example.com/clean/internal/platform/logger"
	"example.com/clean/internal/services/user/userimpl"
)

func Run() { api.Serve(userimpl.ProvideService(logger.New())) }
