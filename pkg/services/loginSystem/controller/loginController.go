package ctrLoginSystem

import (
	"errors"
	"fmt"
	jwtmiddleware "go_template_v3/pkg/middleware/jwt" // ✅ adjust path
	loginmodel "go_template_v3/pkg/services/loginSystem/model"
	"go_template_v3/pkg/services/loginSystem/repository"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	UserRepo *repository.UserRepository
}

type AuthResult struct {
	User         *loginmodel.User `json:"user"`
	AccessToken  string           `json:"access_token"`
	RefreshToken string           `json:"refresh_token"`
}

func (s *AuthService) Login(userIdentity, password, institutionCode string) (*AuthResult, error) {
	if institutionCode == "" {
		return nil, errors.New("institution code is required")
	}

	// --- Find user by username or email ---
	user, err := s.UserRepo.FindByUsername(userIdentity)
	if err != nil || user == nil {
		user, err = s.UserRepo.FindByEmail(userIdentity)
		if err != nil || user == nil {
			return nil, errors.New("user not found")
		}
	}

	// --- Check institution code ---
	if user.InstitutionCode != institutionCode {
		return nil, errors.New("invalid institution code")
	}

	// --- Check account status ---
	switch user.Status {
	case loginmodel.StatusInactive:
		return nil, errors.New("account inactive")
	case loginmodel.StatusLocked:
		return nil, errors.New("account locked")
	case loginmodel.StatusPendingVerification:
		return nil, errors.New("account pending verification")
	}

	// --- Verify password ---
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, errors.New("invalid credentials")
	}

	// --- Successful login ---
	user.IsLoggedIn = true
	user.LastLogin = time.Now()
	user.FailedLoginAttempts = 0 // Optional: reset to 0 on success

	if err := s.UserRepo.UpdateUserLoginStatus(user); err != nil {
		return nil, errors.New("failed to update login status")
	}

	// --- Generate tokens ---
	accessToken, err := jwtmiddleware.GenerateToken(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := jwtmiddleware.GenerateRefreshToken(int(user.ID))
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Save refresh token (optional)
	_ = s.UserRepo.SaveRefreshToken(user.ID, refreshToken, time.Now().Add(7*24*time.Hour))

	return &AuthResult{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *AuthService) Logout(claims jwt.MapClaims, refreshToken string) (*AuthResult, error) {
	// Extract user_id safely
	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		fmt.Println("[JWT DEBUG] claims['user_id'] type:", claims["user_id"])
		return nil, fmt.Errorf("invalid token: user_id missing or wrong type")
	}

	userID := uint(userIDFloat)

	// Lookup user
	user, err := s.UserRepo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	user.IsLoggedIn = false
	if err := s.UserRepo.UpdateUserLoginStatus(user); err != nil {
		return nil, err
	}

	// ✅ revoke refresh token
	_ = s.UserRepo.RevokeRefreshToken(refreshToken)

	return &AuthResult{
		User:         user,
		AccessToken:  "", // token is now invalid
		RefreshToken: "", // refresh token is now invalid
	}, nil
}
