package usertest

import "context"

type FakeService struct{ Err error }

func (f *FakeService) GetByID(_ context.Context, _ string) error { return f.Err }
