package handlers

import (
	"github.com/go-kratos/kratos/v2/transport/http"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Check(ctx http.Context) error {
	return ctx.String(200, "OK")
}
