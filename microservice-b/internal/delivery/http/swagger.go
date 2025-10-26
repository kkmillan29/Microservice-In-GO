package http

// @title Sensor Data Processing API
// @version 1.0
// @description API for processing and retrieving sensor data
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.example.com/support
// @contact.email support@example.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1
// @schemes http

// @securityDefinitions.apikey ApiKeyAuth
// @in query
// @name api_key

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

// LoginRequest represents a login request
// swagger:model LoginRequest
type SwaggerLoginRequest struct {
	// Username for authentication
	// required: true
	Username string `json:"username"`
	// Password for authentication
	// required: true
	Password string `json:"password"`
}

// LoginResponse represents a login response
// swagger:model LoginResponse
type SwaggerLoginResponse struct {
	// JWT token for authentication
	// required: true
	Token string `json:"token"`
	// User information
	// required: true
	User SwaggerUserResponse `json:"user"`
}

// UserResponse represents user information in responses
// swagger:model UserResponse
type SwaggerUserResponse struct {
	// User ID
	// required: true
	ID int `json:"id"`
	// Username
	// required: true
	Username string `json:"username"`
	// Email address
	// required: true
	Email string `json:"email"`
	// User roles
	// required: true
	Roles []string `json:"roles"`
}

// SensorDataResponse represents a sensor data record in responses
// swagger:model SensorDataResponse
type SwaggerSensorDataResponse struct {
	// Sensor data ID
	// required: true
	ID int64 `json:"id"`
	// Sensor value
	// required: true
	SensorValue float64 `json:"sensor_value"`
	// Sensor type (e.g., temperature, humidity)
	// required: true
	SensorType string `json:"sensor_type"`
	// Custom identifier 1
	// required: true
	ID1 string `json:"id1"`
	// Custom identifier 2
	// required: true
	ID2 int `json:"id2"`
	// Timestamp when the data was created
	// required: true
	// example: 2023-01-01T12:00:00Z
	CreatedAt string `json:"created_at"`
}

// PaginatedResponse represents a paginated response
// swagger:model PaginatedResponse
type SwaggerPaginatedResponse struct {
	// Array of sensor data records
	// required: true
	Data []SwaggerSensorDataResponse `json:"data"`
	// Total number of records
	// required: true
	Total int `json:"total"`
	// Current page number
	// required: true
	Page int `json:"page"`
	// Number of records per page
	// required: true
	PageSize int `json:"page_size"`
	// Total number of pages
	// required: true
	TotalPages int `json:"total_pages"`
}

// UpdateSensorDataRequest represents a request to update sensor data
// swagger:model UpdateSensorDataRequest
type SwaggerUpdateSensorDataRequest struct {
	// New sensor value
	// required: true
	SensorValue float64 `json:"sensor_value"`
}

// FilterRequest represents filter criteria for querying or deleting sensor data
// swagger:model FilterRequest
type SwaggerFilterRequest struct {
	// Filter by custom identifier 1
	ID1 *string `json:"id1"`
	// Filter by custom identifier 2
	ID2 *int `json:"id2"`
	// Filter by sensor type
	SensorType *string `json:"sensor_type"`
	// Filter by start time
	// example: 2023-01-01T00:00:00Z
	StartTime *string `json:"start_time"`
	// Filter by end time
	// example: 2023-01-31T23:59:59Z
	EndTime *string `json:"end_time"`
}

// ErrorResponse represents an error response
// swagger:model ErrorResponse
type SwaggerErrorResponse struct {
	// Error message
	// required: true
	Error string `json:"error"`
}

// SuccessResponse represents a generic success response
// swagger:model SuccessResponse
type SwaggerSuccessResponse struct {
	// Success status
	// required: true
	Success bool `json:"success"`
	// Success message
	// required: true
	Message string `json:"message"`
}

// DeleteResponse represents a response for delete operations
// swagger:model DeleteResponse
type SwaggerDeleteResponse struct {
	// Success status
	// required: true
	Success bool `json:"success"`
	// Success message
	// required: true
	Message string `json:"message"`
	// Number of deleted rows
	// required: true
	DeletedRows int `json:"deleted_rows"`
}