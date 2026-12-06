package userimpl

import (
	"example.com/imports/internal/server"
	"example.com/imports/internal/services/order/orderimpl"
)

func Run() { server.Run(); orderimpl.Run() }
