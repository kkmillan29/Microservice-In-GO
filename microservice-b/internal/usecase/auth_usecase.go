package usecase

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sensor-microservices/microservice-b/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

// AuthUseCase implements the domain.AuthUseCase interface
type AuthUseCase struct {
	userRepo domain.UserRepository
	jwtSecret string
	tokenExpiry time.Duration
}

// JWTClaims represents the claims in the JWT token
type JWTClaims struct {
	UserID int      `json:"user_id"`
	Roles  []string `json:"roles"`
	jwt.RegisteredClaims
}

// NewAuthUseCase creates a new authentication use case
func NewAuthUseCase(userRepo domain.UserRepository, jwtSecret string, tokenExpiry time.Duration) domain.AuthUseCase {
	return &AuthUseCase{
		userRepo: userRepo,
		jwtSecret: jwtSecret,
		tokenExpiry: tokenExpiry,
	}
}

// Authenticate verifies user credentials and returns the user if valid
func (uc *AuthUseCase) Authenticate(username, password string) (*domain.User, error) {
	user, err := uc.userRepo.GetByUsername(username)
	if err != nil {
		return nil, err
	}
	
	if user == nil {
		return nil, errors.New("invalid username or password")
	}
	
	// Compare password hash
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, errors.New("invalid username or password")
	}
	
	return user, nil
}

// ValidateAPIKey validates an API key and returns the associated user
func (uc *AuthUseCase) ValidateAPIKey(key string) (*domain.User, error) {
	user, err := uc.userRepo.GetByAPIKey(key)
	if err != nil {
		return nil, err
	}
	
	if user == nil {
		return nil, errors.New("invalid or expired API key")
	}
	
	return user, nil
}

// GenerateToken creates a JWT token for a user
func (uc *AuthUseCase) GenerateToken(user *domain.User) (string, error) {
	expirationTime := time.Now().Add(uc.tokenExpiry)
	
	claims := &JWTClaims{
		UserID: user.ID,
		Roles:  user.Roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   user.Username,
		},
	}
	
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(uc.jwtSecret))
	
	return tokenString, err
}

// ValidateToken validates a JWT token and returns the associated user
func (uc *AuthUseCase) ValidateToken(tokenString string) (*domain.User, error) {
	claims := &JWTClaims{}
	
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(uc.jwtSecret), nil
	})
	
	if err != nil {
		return nil, err
	}
	
	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	
	user, err := uc.userRepo.GetByID(claims.UserID)
	if err != nil {
		return nil, err
	}
	
	if user == nil {
		return nil, errors.New("user not found")
	}
	
	return user, nil
}