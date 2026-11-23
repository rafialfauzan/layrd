package user

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Username  string         `gorm:"uniqueIndex;size:100;not null;check:chk_users_username_length,char_length(trim(username)) >= 3" json:"username"`
	Email     string         `gorm:"uniqueIndex;size:150;not null;check:chk_users_email_not_empty,char_length(trim(email)) > 0" json:"email"`
	Password  string         `gorm:"size:255;not null;check:chk_users_password_not_empty,char_length(password) > 0" json:"-"`
	Role      string         `gorm:"size:50;not null;default:'user';index;check:chk_users_role_not_empty,char_length(trim(role)) > 0" json:"role"`
	Avatar    string         `gorm:"size:255;not null;default:''" json:"avatar"`
	IsActive  bool           `gorm:"not null;default:true" json:"is_active"`
	CreatedAt time.Time      `gorm:"not null" json:"created_at"`
	UpdatedAt time.Time      `gorm:"not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (User) TableName() string {
	return "users"
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=100"`
	Email    string `json:"email" binding:"required,email,max=150"`
	Password string `json:"password" binding:"required,min=8,max=72"`
}

type UpdateUserRequest struct {
	Username *string `json:"username" binding:"omitempty,min=3,max=100"`
	Email    *string `json:"email" binding:"omitempty,email,max=150"`
	Avatar   *string `json:"avatar" binding:"omitempty,max=255"`
}

type LoginRequest struct {
	Identifier string `json:"identifier" binding:"required,max=150"`
	Password   string `json:"password" binding:"required,max=72"`
}

type LoginResponse struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	User        LoginUser `json:"user"`
}

type LoginUser struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Avatar   string `json:"avatar,omitempty"`
}
