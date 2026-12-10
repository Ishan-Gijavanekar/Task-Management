package http

import (
	"crypto/subtle"
	"strings"

	"github.com/Ishan-Gijavanekar/task-service/internal/domain"
	"github.com/Ishan-Gijavanekar/task-service/internal/service"
	"github.com/gofiber/fiber/v2"
)

type notificationAccessBody struct {
	WorkspaceID string   `json:"workspaceId"`
	ProjectID   string   `json:"projectId"`
	TaskID      string   `json:"taskId"`
	UserIDs     []string `json:"userIds"`
}

func RegisterNotificationAccess(router fiber.Router, access *service.NotificationAccess, token string) {
	router.Post("/notification-access/check", serviceAuthentication(token), func(c *fiber.Ctx) error {
		var body notificationAccessBody
		if err := c.BodyParser(&body); err != nil {
			return fail(c, domain.ErrInvalidArgument)
		}
		results, err := access.Check(c.UserContext(), service.NotificationAccessRequest{WorkspaceID: body.WorkspaceID, ProjectID: body.ProjectID, TaskID: body.TaskID, UserIDs: body.UserIDs})
		if err != nil {
			return fail(c, err)
		}
		return c.JSON(fiber.Map{"results": results})
	})
}

func serviceAuthentication(expected string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		parts := strings.Fields(c.Get(fiber.HeaderAuthorization))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") || len(parts[1]) != len(expected) || subtle.ConstantTimeCompare([]byte(parts[1]), []byte(expected)) != 1 {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": fiber.Map{"code": "unauthenticated", "message": "service authentication required"}})
		}
		return c.Next()
	}
}
