package middleware

import (
	"strings"

	"food-rescue/pkg"

	"github.com/gofiber/fiber/v2"
)

func AuthMiddleware(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")

		if authHeader == "" {
			return pkg.Error(c, fiber.StatusUnauthorized, "Token autentikasi tidak ditemukan")
		}

		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return pkg.Error(c, fiber.StatusUnauthorized, "Format token tidak valid")
		}

		tokenString := strings.TrimSpace(parts[1])
		if tokenString == "" {
			return pkg.Error(c, fiber.StatusUnauthorized, "Token autentikasi tidak ditemukan")
		}

		claims, err := pkg.ValidateJWT(tokenString, jwtSecret)
		if err != nil {
			return pkg.Error(c, fiber.StatusUnauthorized, "Token tidak valid atau sudah kedaluwarsa")
		}

		c.Locals("userID", claims.UserID)
		c.Locals("role", claims.Role)

		return c.Next()
	}
}
