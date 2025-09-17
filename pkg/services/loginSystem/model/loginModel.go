package loginmodel

import "time"

type UserStatus string

const (
	StatusActive              UserStatus = "active"
	StatusInactive            UserStatus = "inactive"
	StatusLocked              UserStatus = "locked"
	StatusPendingVerification UserStatus = "pending_verification"
)

type User struct {
	ID                    uint   `json:"id"` // map from API "user_id" or "id"
	Username              string `json:"username"`
	StaffID               string `json:"staff_id"`
	FirstName             string `json:"first_name"`
	MiddleName            string `json:"middle_name"`
	LastName              string `json:"last_name"`
	Email                 string `json:"email"`
	PhoneNo               string `json:"phone_no"`
	InstitutionID         int    `json:"institution_id"`
	InstitutionCode       string `json:"institution_code"`
	InstitutionName       string `json:"institution_name"`
	ApplicationCode       string `json:"application_code"`
	ApplicationName       string `json:"application_name"`
	Birthdate             string `json:"birthdate"`
	RequiresPasswordReset bool   `json:"requires_password_reset"`
	Token                 string `json:"token"`
	IsLoggedIn            bool   `json:"is_logged_in"`
	JobLevel              string `json:"job_level"`
	JobPosition           string `json:"job_position"`
	JobGrade              string `json:"job_grade"`
	ProfilePic            string `json:"profile_pic"`

	PasswordHash        string     `json:"-"` // local DB only
	Status              UserStatus `json:"status"`
	LastLogin           time.Time  `json:"last_login"`
	FailedLoginAttempts int        `json:"failed_login_attempts"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
	DeletedAt           *time.Time `json:"deleted_at"` // will show null if nil
}

type RefreshToken struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Token     string    `gorm:"uniqueIndex;not null" json:"token"`
	Revoked   bool      `gorm:"default:false" json:"revoked"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}
