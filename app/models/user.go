package models

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	IsAdmin         bool       `json:"is_admin"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// HasVerifiedEmail implements auth.MustVerifyEmail.
func (u User) HasVerifiedEmail() bool {
	return u.EmailVerifiedAt != nil
}

// EmailForVerification implements auth.MustVerifyEmail.
func (u User) EmailForVerification() string {
	return u.Email
}

// MailAddress implements mail.Recipient.
func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

// FindUserByEmail returns the user with email, or nil when none exists.
func FindUserByEmail(ctx context.Context, email string) (*User, error) {
	user, err := db.Table("users").Where("email", "=", email).First[User](ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}
