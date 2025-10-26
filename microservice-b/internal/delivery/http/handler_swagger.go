package http

// This file contains Swagger documentation for the HTTP handler endpoints

// @Summary Login with username and password
// @Description Authenticate a user and return a JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} LoginResponse "Successful login"
// @Failure 400 {object} ErrorResponse "Invalid request"
// @Failure 401 {object} ErrorResponse "Authentication failed"
// @Router /auth/login [post]
func (h *Handler) loginSwagger() {}

// @Summary Get sensor data by ID
// @Description Retrieve a specific sensor data record by its ID
// @Tags sensor-data
// @Accept json
// @Produce json
// @Param id path int true "Sensor Data ID"
// @Success 200 {object} SensorDataResponse "Sensor data record"
// @Failure 400 {object} ErrorResponse "Invalid ID"
// @Failure 404 {object} ErrorResponse "Record not found"
// @Failure 500 {object} ErrorResponse "Server error"
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /sensor-data/{id} [get]
func (h *Handler) getSensorDataByIDSwagger() {}

// @Summary Get sensor data by filter
// @Description Retrieve sensor data records based on filter criteria
// @Tags sensor-data
// @Accept json
// @Produce json
// @Param id1 query string false "Filter by ID1"
// @Param id2 query int false "Filter by ID2"
// @Param sensor_type query string false "Filter by sensor type"
// @Param start_time query string false "Filter by start time (RFC3339 format)"
// @Param end_time query string false "Filter by end time (RFC3339 format)"
// @Param page query int false "Page number (default: 1)"
// @Param page_size query int false "Page size (default: 10, max: 100)"
// @Success 200 {object} PaginatedResponse "Paginated sensor data records"
// @Failure 400 {object} ErrorResponse "Invalid filter parameters"
// @Failure 500 {object} ErrorResponse "Server error"
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /sensor-data [get]
func (h *Handler) getSensorDataByFilterSwagger() {}

// @Summary Update sensor data
// @Description Update a specific sensor data record by its ID
// @Tags sensor-data
// @Accept json
// @Produce json
// @Param id path int true "Sensor Data ID"
// @Param request body UpdateSensorDataRequest true "Updated sensor data"
// @Success 200 {object} SuccessResponse "Update successful"
// @Failure 400 {object} ErrorResponse "Invalid request"
// @Failure 404 {object} ErrorResponse "Record not found"
// @Failure 500 {object} ErrorResponse "Server error"
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /sensor-data/{id} [put]
func (h *Handler) updateSensorDataSwagger() {}

// @Summary Delete sensor data by ID
// @Description Delete a specific sensor data record by its ID
// @Tags sensor-data
// @Accept json
// @Produce json
// @Param id path int true "Sensor Data ID"
// @Success 200 {object} SuccessResponse "Delete successful"
// @Failure 400 {object} ErrorResponse "Invalid ID"
// @Failure 404 {object} ErrorResponse "Record not found"
// @Failure 500 {object} ErrorResponse "Server error"
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /sensor-data/{id} [delete]
func (h *Handler) deleteSensorDataByIDSwagger() {}

// @Summary Delete sensor data by filter
// @Description Delete sensor data records based on filter criteria
// @Tags sensor-data
// @Accept json
// @Produce json
// @Param filter body FilterRequest true "Filter criteria"
// @Success 200 {object} DeleteResponse "Delete successful"
// @Failure 400 {object} ErrorResponse "Invalid filter parameters"
// @Failure 500 {object} ErrorResponse "Server error"
// @Security ApiKeyAuth
// @Security BearerAuth
// @Router /sensor-data/filter [delete]
func (h *Handler) deleteSensorDataByFilterSwagger() {}