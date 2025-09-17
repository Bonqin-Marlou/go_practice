package repository

import (
	loginmodel "go_template_v3/pkg/services/loginSystem/model"
	"time"

	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func (r *UserRepository) FindByEmail(email string) (*loginmodel.User, error) {
	var user loginmodel.User
	if err := r.DB.Table("users").Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByUsername(username string) (*loginmodel.User, error) {
	var user loginmodel.User
	if err := r.DB.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) UpdateUserLoginStatus(user *loginmodel.User) error {
	return r.DB.Model(user).Updates(map[string]interface{}{
		"is_logged_in":          user.IsLoggedIn,
		"last_login":            user.LastLogin,
		"failed_login_attempts": user.FailedLoginAttempts,
		"status":                user.Status,
	}).Error
}

func (r *UserRepository) FindByID(id uint) (*loginmodel.User, error) {
	var user loginmodel.User
	if err := r.DB.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// SaveRefreshToken stores a new refresh token in the DB
func (r *UserRepository) SaveRefreshToken(userID uint, token string, expiresAt time.Time) error {
	// delete existing tokens for this user
	r.DB.Where("user_id = ?", userID).Delete(&loginmodel.RefreshToken{})

	// insert new one
	return r.DB.Create(&loginmodel.RefreshToken{
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
		Revoked:   false,
	}).Error
}

// IsRefreshTokenValid checks if token exists, not expired, not revoked
func (r *UserRepository) IsRefreshTokenValid(token string) (bool, error) {
	var rt loginmodel.RefreshToken
	err := r.DB.Where("token = ? AND revoked = false AND expires_at > ?", token, time.Now()).
		First(&rt).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// RevokeRefreshToken marks the token as revoked
func (r *UserRepository) RevokeRefreshToken(token string) error {
	return r.DB.Model(&loginmodel.RefreshToken{}).
		Where("token = ?", token).
		Update("revoked", true).Error
}
