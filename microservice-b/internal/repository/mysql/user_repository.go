package mysql

import (
	"database/sql"
	"time"

	"github.com/sensor-microservices/microservice-b/internal/domain"
)

// MySQLUserRepository implements the UserRepository interface
type MySQLUserRepository struct {
	db *sql.DB
}

// NewMySQLUserRepository creates a new MySQL user repository
func NewMySQLUserRepository(db *sql.DB) domain.UserRepository {
	return &MySQLUserRepository{
		db: db,
	}
}

// GetByID retrieves a user by ID
func (r *MySQLUserRepository) GetByID(id int) (*domain.User, error) {
	query := `
		SELECT id, username, password_hash, email, created_at, updated_at
		FROM users
		WHERE id = ?
	`
	
	var user domain.User
	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	
	// Get user roles
	roles, err := r.getUserRoles(user.ID)
	if err != nil {
		return nil, err
	}
	user.Roles = roles
	
	return &user, nil
}

// GetByUsername retrieves a user by username
func (r *MySQLUserRepository) GetByUsername(username string) (*domain.User, error) {
	query := `
		SELECT id, username, password_hash, email, created_at, updated_at
		FROM users
		WHERE username = ?
	`
	
	var user domain.User
	err := r.db.QueryRow(query, username).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	
	// Get user roles
	roles, err := r.getUserRoles(user.ID)
	if err != nil {
		return nil, err
	}
	user.Roles = roles
	
	return &user, nil
}

// GetByAPIKey retrieves a user by API key
func (r *MySQLUserRepository) GetByAPIKey(key string) (*domain.User, error) {
	query := `
		SELECT u.id, u.username, u.password_hash, u.email, u.created_at, u.updated_at
		FROM users u
		JOIN api_keys ak ON u.id = ak.user_id
		WHERE ak.api_key = ? AND ak.expires_at > NOW()
	`
	
	var user domain.User
	err := r.db.QueryRow(query, key).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	
	// Get user roles
	roles, err := r.getUserRoles(user.ID)
	if err != nil {
		return nil, err
	}
	user.Roles = roles
	
	return &user, nil
}

// CreateAPIKey creates a new API key for a user
func (r *MySQLUserRepository) CreateAPIKey(userID int, expiresAt time.Time) (*domain.APIKey, error) {
	// Generate a random API key (in a real application, use a secure method)
	apiKey := generateRandomAPIKey()
	
	query := `
		INSERT INTO api_keys (api_key, user_id, expires_at)
		VALUES (?, ?, ?)
	`
	
	result, err := r.db.Exec(query, apiKey, userID, expiresAt)
	if err != nil {
		return nil, err
	}
	
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	
	return &domain.APIKey{
		ID:        int(id),
		Key:       apiKey,
		UserID:    userID,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}, nil
}

// getUserRoles retrieves the roles for a user
func (r *MySQLUserRepository) getUserRoles(userID int) ([]string, error) {
	query := `
		SELECT r.name
		FROM roles r
		JOIN user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = ?
	`
	
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var roles []string
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	
	return roles, nil
}

// generateRandomAPIKey generates a random API key
// In a real application, use a secure method like crypto/rand
func generateRandomAPIKey() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const length = 32
	
	key := make([]byte, length)
	for i := range key {
		key[i] = charset[time.Now().UnixNano()%int64(len(charset))]
		time.Sleep(1 * time.Nanosecond) // Add a tiny delay to change the seed
	}
	
	return string(key)
}