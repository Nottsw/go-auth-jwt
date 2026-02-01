package handler

import (
	"auth/model"
	"auth/usecase"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type AuthHandler struct {
	uc usecase.AuthUsecase
}

func NewAuthHandler(uc usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

var jwtKey = []byte(getJWTKey())

func getJWTKey() string {
	key := os.Getenv("JWT_SECRET")
	if key == "" {
		key = "default_secret" // fallback สำหรับ dev เท่านั้น
	}
	return key
}

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register() fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req RegisterRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid JSON")
		}

		if req.Username == "" || req.Password == "" {
			return c.Status(fiber.StatusBadRequest).SendString("Username and password required")
		}

		err := h.uc.Register(req.Username, req.Password)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key") {
				return c.Status(fiber.StatusBadRequest).SendString("Username already taken")
			}
			println("register error:", err.Error())
			return c.Status(fiber.StatusInternalServerError).SendString("Registration failed")
		}

		return c.SendString("User registered successfully")
	}
}



func (h *AuthHandler) Login() fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).SendString("Invalid JSON")
		}

		user, err := h.uc.Login(req.Username, req.Password)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).SendString("Invalid credentials")
		}

		exp := time.Now().Add(time.Hour)
		claims := &model.Claims{
			Username: user.Username,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(exp),
			},
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenStr, err := token.SignedString(jwtKey)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Token generation failed")
		}

		return c.SendString(tokenStr)
	}
}

func (h *AuthHandler) Protected() fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := c.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).SendString("Missing token")
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")
		claims := &model.Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtKey, nil
		})

		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).SendString("Invalid token")
		}

		return c.SendString("Welcome " + claims.Username + "!")
	}
}
