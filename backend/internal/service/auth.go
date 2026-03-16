package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jessebett/tuende/internal/model"
	"github.com/jessebett/tuende/internal/repository"
)

type AuthService struct {
	userRepo  *repository.UserRepository
	jwtSecret []byte
}

func NewAuthService(userRepo *repository.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		jwtSecret: []byte(jwtSecret),
	}
}

// RegisterInput is the data needed to register a new user
type RegisterInput struct {
	Phone string `json:"phone" binding:"required"` // Format: 254XXXXXXXXX
	Name  string `json:"name" binding:"required"`
}

// LoginInput is the data needed to log in
type LoginInput struct {
	Phone string `json:"phone" binding:"required"` // Format: 254XXXXXXXXX
}

// AuthResponse is returned on successful register/login
type AuthResponse struct {
	Token string      `json:"token"`
	User  *model.User `json:"user"`
}

// Register creates a new user and returns a JWT token
func (s *AuthService) Register(input RegisterInput) (*AuthResponse, error) {
	// Check if user already exists
	existing, _ := s.userRepo.FindByPhone(input.Phone)
	if existing != nil {
		return nil, errors.New("phone number already registered")
	}

	user := &model.User{
		Phone: input.Phone,
		Name:  input.Name,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, errors.New("failed to create user")
	}

	token, err := s.generateToken(user.ID)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &AuthResponse{Token: token, User: user}, nil
}

// Login finds an existing user by phone and returns a JWT token
// For MVP we skip OTP — just phone-based login
func (s *AuthService) Login(input LoginInput) (*AuthResponse, error) {
	user, err := s.userRepo.FindByPhone(input.Phone)
	if err != nil {
		return nil, errors.New("user not found, please register first")
	}

	token, err := s.generateToken(user.ID)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &AuthResponse{Token: token, User: user}, nil
}

// GetUser returns user by ID (for the /me endpoint)
func (s *AuthService) GetUser(userID uuid.UUID) (*model.User, error) {
	return s.userRepo.FindByID(userID)
}

// UpdateUser updates user profile
func (s *AuthService) UpdateUser(userID uuid.UUID, name, email string) (*model.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if name != "" {
		user.Name = name
	}
	if email != "" {
		user.Email = email
	}

	if err := s.userRepo.Update(user); err != nil {
		return nil, errors.New("failed to update user")
	}

	return user, nil
}

// ValidateToken parses and validates a JWT, returning the user ID
func (s *AuthService) ValidateToken(tokenString string) (uuid.UUID, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return uuid.Nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return uuid.Nil, errors.New("invalid claims")
	}

	userIDStr, ok := claims["user_id"].(string)
	if !ok {
		return uuid.Nil, errors.New("invalid user_id in token")
	}

	return uuid.Parse(userIDStr)
}

// generateToken creates a JWT for the given user ID
func (s *AuthService) generateToken(userID uuid.UUID) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID.String(),
		"exp":     time.Now().Add(30 * 24 * time.Hour).Unix(), // 30 days for MVP
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}
