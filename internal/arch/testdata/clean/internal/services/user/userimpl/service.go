package userimpl

import (
	"context"

	"example.com/clean/internal/platform/logger"
	"example.com/clean/internal/services/user"
)

type Service struct{ log logger.Logger }

var _ user.Service = (*Service)(nil)

func ProvideService(log logger.Logger) *Service { return &Service{log: log} }

func (s *Service) GetByID(_ context.Context, _ string) error { return nil }
