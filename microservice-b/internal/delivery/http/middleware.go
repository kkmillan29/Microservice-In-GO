package http

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/sensor-microservices/microservice-b/internal/domain"
)

// AuthMiddleware provides JWT and API key authentication
type AuthMiddleware struct {
	authUseCase domain.AuthUseCase
}

// NewAuthMiddleware creates a new auth middleware
func NewAuthMiddleware(authUseCase domain.AuthUseCase) *AuthMiddleware {
	return &AuthMiddleware{
		authUseCase: authUseCase,
	}
}

// Authenticate is a middleware that checks for valid JWT token or API key
func (m *AuthMiddleware) Authenticate(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Check for API key in query parameter
		apiKey := c.QueryParam("api_key")
		if apiKey != "" {
			user, err := m.authUseCase.ValidateAPIKey(apiKey)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid API key"})
			}
			// Store user in context
			c.Set("user", user)
			return next(c)
		}

		// Check for JWT token in Authorization header
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" {
			return c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Authorization header required"})
		}

		// Extract token from Bearer schema
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			return c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid authorization format"})
		}

		token := parts[1]
		user, err := m.authUseCase.ValidateToken(token)
		if err != nil {
			return c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid or expired token"})
		}

		// Store user in context
		c.Set("user", user)
		return next(c)
	}
}

// RequireRole is a middleware that checks if the user has the required role
func (m *AuthMiddleware) RequireRole(role string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userObj := c.Get("user")
			if userObj == nil {
				return c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "User not authenticated"})
			}

			user, ok := userObj.(*domain.User)
			if !ok {
				return c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Invalid user object"})
			}

			// Check if user has the required role
			hasRole := false
			for _, r := range user.Roles {
				if r == role {
					hasRole = true
					break
				}
			}

			if !hasRole {
				return c.JSON(http.StatusForbidden, ErrorResponse{Error: "Insufficient permissions"})
			}

			return next(c)
		}
	}
}