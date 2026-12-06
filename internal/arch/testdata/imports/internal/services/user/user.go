package user

import (
	"net/http"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"example.com/imports/internal/platform/logger"
	"example.com/imports/internal/services/order/orderimpl"
)

var (
	_ = http.StatusOK
	_ *mongo.Client
	_ = logger.Name
	_ = orderimpl.Run
)
