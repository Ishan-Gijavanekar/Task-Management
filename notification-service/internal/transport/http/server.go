package http

import (
	"errors"
	"log/slog"
	"time"

	"github.com/Ishan-Gijavanekar/notification-service/internal/auth"
	"github.com/Ishan-Gijavanekar/notification-service/internal/domain"
	"github.com/Ishan-Gijavanekar/notification-service/internal/service"
	"github.com/gofiber/fiber/v2"

	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

func NewServer(
	logger *slog.Logger,
	health *HealthHandler,
	notifications *service.Service,
	authentication *auth.Manager,
) *fiber.App {

	app := fiber.New(
		fiber.Config{
			AppName:               "Notification Service",
			DisableStartupMessage: true,
			BodyLimit:             2 * 1024 * 1024,
			ReadTimeout:           10 * time.Second,
			IdleTimeout:           60 * time.Second,
			ErrorHandler: func(c *fiber.Ctx, err error) error {
				code := fiber.StatusInternalServerError
				message := "internal server error"
				if fiberErr, ok := err.(*fiber.Error); ok {
					code = fiberErr.Code

					if code < 500 {
						message = fiberErr.Message
					}
				}
				switch {
				case errors.Is(err, domain.ErrInvalidArgument), errors.Is(err, domain.ErrInvalidCursor):
					code, message = fiber.StatusBadRequest, "invalid request"
				case errors.Is(err, domain.ErrNotFound):
					code, message = fiber.StatusNotFound, "not found"
				case errors.Is(err, domain.ErrConflict):
					code, message = fiber.StatusConflict, "conflict"
				}
				if code >= 500 {
					logger.Error(
						"http request failed",
						"path", c.Path(),
						"error", err,
					)
				}
				return c.Status(code).JSON(
					fiber.Map{
						"error": message,
					},
				)
			},
		},
	)

	app.Use(requestid.New())
	app.Use(recover.New())

	app.Get("/livez", health.Liveliness)
	app.Get("/readyz", health.Readiness)
	if notifications != nil && authentication != nil {
		api := app.Group("/api/v1", authentication.Fiber())
		NewNotificationHandler(notifications).Register(api)
	}

	return app
}
