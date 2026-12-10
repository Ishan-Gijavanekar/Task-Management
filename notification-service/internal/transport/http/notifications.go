package http

import (
	"strconv"

	"github.com/Ishan-Gijavanekar/notification-service/internal/domain"
	"github.com/Ishan-Gijavanekar/notification-service/internal/service"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type NotificationHandler struct{ service *service.Service }

func NewNotificationHandler(service *service.Service) *NotificationHandler {
	return &NotificationHandler{service: service}
}

func (h *NotificationHandler) Register(router fiber.Router) {
	router.Get("/notifications", h.list)
	router.Get("/notifications/unread-count", h.unreadCount)
	router.Post("/notifications/read", h.markAllRead)
	router.Post("/notifications/:notificationId/read", h.markRead)
	router.Get("/notification-preferences", h.getPreferences)
	router.Put("/notification-preferences", h.updatePreferences)
	router.Patch("/notification-preferences", h.updatePreferences)
}

func actor(c *fiber.Ctx) string { value, _ := c.Locals("actorId").(string); return value }

func (h *NotificationHandler) list(c *fiber.Ctx) error {
	limit, err := strconv.ParseInt(c.Query("limit", "50"), 10, 64)
	if err != nil {
		return domain.ErrInvalidArgument
	}
	filter := domain.NotificationFIlter{UnreadOnly: c.QueryBool("unread"), Type: domain.NotificationType(c.Query("type")), Cursor: c.Query("cursor"), Limit: limit}
	if raw := c.Query("workspaceId"); raw != "" {
		id, parseErr := primitive.ObjectIDFromHex(raw)
		if parseErr != nil {
			return domain.ErrInvalidArgument
		}
		filter.WorkspaceID = &id
	}
	page, err := h.service.ListNotifications(c.UserContext(), actor(c), filter)
	if err != nil {
		return err
	}
	return c.JSON(page)
}

func (h *NotificationHandler) unreadCount(c *fiber.Ctx) error {
	count, err := h.service.GetUnreadCount(c.UserContext(), actor(c))
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"count": count})
}

func (h *NotificationHandler) markRead(c *fiber.Ctx) error {
	if err := h.service.MarkNotificationread(c.UserContext(), actor(c), c.Params("notificationId")); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *NotificationHandler) markAllRead(c *fiber.Ctx) error {
	count, err := h.service.MarkAllNotificationRows(c.UserContext(), actor(c))
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"updated": count})
}

func (h *NotificationHandler) getPreferences(c *fiber.Ctx) error {
	preferences, err := h.service.GetPreferances(c.UserContext(), actor(c))
	if err != nil {
		return err
	}
	return c.JSON(preferences)
}

func (h *NotificationHandler) updatePreferences(c *fiber.Ctx) error {
	var input domain.UpdatePreferanceInput
	if err := c.BodyParser(&input); err != nil {
		return domain.ErrInvalidArgument
	}
	preferences, err := h.service.UpdatePreferances(c.UserContext(), actor(c), input)
	if err != nil {
		return err
	}
	return c.JSON(preferences)
}
