package services

import (
	"errors"

	"github.com/Twin-Byte-Solution/employeelist-backend/internal/config"
	repositories "github.com/Twin-Byte-Solution/employeelist-backend/internal/repositories"
	"github.com/Twin-Byte-Solution/employeelist-backend/pkg/auth"
	"github.com/google/uuid"
)

type AuthService interface {
	Login(email, password string) (*auth.TokenPair, *UserInfo, error)
	ValidateToken(tokenString string) (*auth.JWTClaims, error)
}

type UserInfo struct {
	ID        uuid.UUID
	Email     string
	FirstName string
	LastName  string
	Role      string
}

type authService struct {
	userRepo repositories.UserRepository
	cfg      *config.Config
}

func NewAuthService(userRepo repositories.UserRepository, cfg *config.Config) AuthService {
	return &authService{
		userRepo: userRepo,
		cfg:      cfg,
	}
}

func (s *authService) Login(email, password string) (*auth.TokenPair, *UserInfo, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, nil, errors.New("invalid credentials")
	}

	// Verify password
	if err := auth.VerifyPassword(user.Password, password); err != nil {
		return nil, nil, errors.New("invalid credentials")
	}

	// Check if user is active
	if !user.Status {
		return nil, nil, errors.New("user account is inactive")
	}

	// Generate token pair
	tokenPair, err := auth.GenerateTokenPair(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, nil, errors.New("failed to generate token")
	}

	userInfo := &UserInfo{
		ID:        user.ID,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Role:      user.Role,
	}

	return tokenPair, userInfo, nil
}

func (s *authService) ValidateToken(tokenString string) (*auth.JWTClaims, error) {
	return auth.ValidateToken(tokenString)
}
