package auth

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Role string

type User struct {
	ID       uuid.UUID     `gorm:"type:uuid;primaryKey" json:"id"`
	Name     string        `json:"name"`
	Email    string        `gorm:"uniqueIndex" json:"email"`
	Sessions []UserSession `gorm:"foreignKey:UserID" json:"-"`

	Role Role `gorm:"type:varchar(20);not null;default:PARTICIPANT" json:"role"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

type LoginRequest struct {
	ID     uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	OTP    string    `json:"-"`
	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User   *User     `json:"-"`

	CreatedAt time.Time `json:"createdAt"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type UserSession struct {
	ID     uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserID uuid.UUID `gorm:"type:uuid;not null;index" json:"userId"`
	User   *User     `json:"-"`
	Token  string    `gorm:"not null;uniqueIndex" json:"-"`

	CreatedAt time.Time `json:"createdAt"`
	ExpiresAt time.Time `json:"expiresAt"`
}
