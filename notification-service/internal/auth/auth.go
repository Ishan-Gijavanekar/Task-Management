package auth

import (
	"strings"

	"github.com/Ishan-Gijavanekar/notification-service/internal/domain"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

type Manager struct {
	keys   map[string][]byte
	issuer string
}

func New(keys map[string]string, issuer string) *Manager {
	parsed := map[string][]byte{}
	for id, key := range keys {
		if id != "" && key != "" {
			parsed[id] = []byte(key)
		}
	}
	return &Manager{keys: parsed, issuer: issuer}
}

func (m *Manager) Validate(raw string) (string, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, domain.ErrInvalidArgument
		}
		kid, _ := token.Header["kid"].(string)
		key, ok := m.keys[kid]
		if !ok {
			return nil, domain.ErrInvalidArgument
		}
		return key, nil
	}, jwt.WithIssuer(m.issuer), jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !token.Valid || claims.UserID == "" || claims.Subject != claims.UserID {
		return "", domain.ErrInvalidArgument
	}
	return claims.UserID, nil
}

func (m *Manager) Fiber() fiber.Handler {
	return func(c *fiber.Ctx) error {
		parts := strings.Fields(c.Get(fiber.HeaderAuthorization))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			return fiber.ErrUnauthorized
		}
		actorID, err := m.Validate(parts[1])
		if err != nil {
			return fiber.ErrUnauthorized
		}
		c.Locals("actorId", actorID)
		return c.Next()
	}
}
