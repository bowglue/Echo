package middleware

import "echo/internal/core/logger"

type MiddlewareContainer struct {
	Log logger.AppLogger
}

func New(log logger.AppLogger) *MiddlewareContainer {
	return &MiddlewareContainer{Log: log}
}
