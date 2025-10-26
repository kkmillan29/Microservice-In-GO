package http

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/sensor-microservices/microservice-a/internal/domain"
)

// FrequencyRequest represents a request to change the data generation frequency
type FrequencyRequest struct {
	IntervalMs int `json:"interval_ms"`
}

// Handler handles HTTP requests for the sensor microservice
type Handler struct {
	generator domain.SensorGenerator
}

// NewHandler creates a new HTTP handler
func NewHandler(generator domain.SensorGenerator) *Handler {
	return &Handler{
		generator: generator,
	}
}

// SetupRoutes configures the HTTP routes
func (h *Handler) SetupRoutes(e *echo.Echo) {
	e.GET("/health", h.HealthCheck)
	e.GET("/config", h.GetConfig)
	e.POST("/config/frequency", h.SetFrequency)
}

// HealthCheck handles health check requests
func (h *Handler) HealthCheck(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"status": "ok",
		"type":   h.generator.GetSensorType(),
	})
}

// GetConfig returns the current sensor configuration
func (h *Handler) GetConfig(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"sensor_type":      h.generator.GetSensorType(),
		"generation_rate_ms": h.generator.GetGenerationRate().Milliseconds(),
	})
}

// SetFrequency updates the data generation frequency
func (h *Handler) SetFrequency(c echo.Context) error {
	req := new(FrequencyRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request format",
		})
	}

	if req.IntervalMs < 100 {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Interval must be at least 100ms",
		})
	}

	h.generator.SetGenerationRate(time.Duration(req.IntervalMs) * time.Millisecond)

	return c.JSON(http.StatusOK, map[string]interface{}{
		"success":            true,
		"message":            "Frequency updated successfully",
		"generation_rate_ms": req.IntervalMs,
	})
}