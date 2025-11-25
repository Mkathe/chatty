package auth

import (
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var JwtSecret []byte

func GenerateToken(userId uuid.UUID) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userId.String(),
		"exp":     time.Now().Add(time.Hour * 24 * 7).Unix(),
	})

	return token.SignedString(JwtSecret)
}

func ParseToken(tokenString string) (uuid.UUID, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return JwtSecret, nil
	})
	if err != nil || !token.Valid {
		return uuid.Nil, err
	}

	claims := token.Claims.(jwt.MapClaims)
	idStr, ok := claims["user_id"].(string)
	if !ok {
		return uuid.Nil, nil
	}
	return uuid.Parse(idStr)
}

func Auth(ctx *fiber.Ctx) error {
	if ctx.Path() == "/login" || ctx.Path() == "/register" || ctx.Path() == "/healthz" || ctx.Path() == "/metrics" {
		return ctx.Next()
	}

	if strings.HasPrefix(ctx.Path(), "/ws/") {
		return ctx.Next()
	}

	header := ctx.Get("Authorization")
	if header == "" {
		return ctx.Status(fiber.StatusUnauthorized).JSON("Missing token")
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return ctx.Status(fiber.StatusUnauthorized).JSON("Invalid authorization header")
	}
	tokenString := parts[1]
	userId, err := ParseToken(tokenString)
	if err != nil {
		return ctx.Status(fiber.StatusUnauthorized).JSON("Invalid token")
	}

	ctx.Locals("user_id", userId)
	return ctx.Next()
}
