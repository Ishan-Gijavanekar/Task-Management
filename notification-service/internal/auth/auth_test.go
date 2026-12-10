package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestValidate(t *testing.T) {
	claims := Claims{UserID: "user-1", RegisteredClaims: jwt.RegisteredClaims{Subject: "user-1", Issuer: "user-service", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute))}}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token.Header["kid"] = "current"
	raw, err := token.SignedString([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	actor, err := New(map[string]string{"current": "secret"}, "user-service").Validate(raw)
	if err != nil || actor != "user-1" {
		t.Fatalf("unexpected validation result %q %v", actor, err)
	}
}

func TestValidateRejectsMismatchedSubject(t *testing.T) {
	claims := Claims{UserID: "user-1", RegisteredClaims: jwt.RegisteredClaims{Subject: "user-2", Issuer: "user-service", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute))}}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token.Header["kid"] = "current"
	raw, _ := token.SignedString([]byte("secret"))
	if _, err := New(map[string]string{"current": "secret"}, "user-service").Validate(raw); err == nil {
		t.Fatal("expected invalid subject")
	}
}
