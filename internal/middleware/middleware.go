package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/user/user-age-api/internal/logger"
	"go.uber.org/zap"
	"time"
)

// LoggingMiddleware logs HTTP requests
func LoggingMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Process request
		err := c.Next()

		// Log request details
		duration := time.Since(start)
		logger.Log.Info("HTTP Request",
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", c.Response().StatusCode()),
			zap.Duration("duration", duration),
			zap.String("ip", c.IP()),
		)

		return err
	}
}

// ErrorHandler handles errors globally
func ErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	logger.Log.Error("Request error",
		zap.Error(err),
		zap.String("path", c.Path()),
		zap.String("method", c.Method()),
	)

	return c.Status(code).JSON(fiber.Map{
		"error": err.Error(),
	})
}
