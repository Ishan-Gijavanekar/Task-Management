package http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestServiceAuthentication(t *testing.T) {
	app := fiber.New()
	app.Get("/internal", serviceAuthentication("secret"), func(c *fiber.Ctx) error { return c.SendStatus(http.StatusNoContent) })
	for _, test := range []struct {
		token  string
		status int
	}{{"", http.StatusUnauthorized}, {"wrong", http.StatusUnauthorized}, {"secret", http.StatusNoContent}} {
		request := httptest.NewRequest(http.MethodGet, "/internal", nil)
		if test.token != "" {
			request.Header.Set("Authorization", "Bearer "+test.token)
		}
		response, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != test.status {
			t.Fatalf("token %q: expected %d, got %d", test.token, test.status, response.StatusCode)
		}
	}
}
