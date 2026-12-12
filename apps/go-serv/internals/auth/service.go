package auth

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperr "github.com/jrtilak/lqs/internals/error"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func requestLoginOtpService(db *gorm.DB, r requestLoginReq) error {
	var user User
	err := db.Where("email = ?", r.Email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		user.Email = r.Email
		if err := db.Create(&user).Error; err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	otp, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return err
	}

	expiryMinutes, _ := strconv.Atoi(os.Getenv("LOGIN_OTP_EXPIRE_IN_MINS"))
	request := LoginRequest{
		ID:        uuid.New(),
		UserID:    user.ID,
		OTP:       fmt.Sprintf("%06d", otp),
		ExpiresAt: time.Now().Add(time.Duration(expiryMinutes) * time.Minute),
	}

	// TODO: send email to user as well

	return db.Create(&request).Error
}

func loginService(db *gorm.DB, r loginReq) (string, string, error) {
	var user User
	var sessionToken string
	err := db.Transaction(func(tx *gorm.DB) error {
		// Lock this user so two logins cannot use the same code.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("email = ?", r.Email).First(&user).Error; err != nil {
			return err
		}

		var request LoginRequest
		if err := tx.Where("user_id = ?", user.ID).
			Order("created_at DESC").First(&request).Error; err != nil {
			return err
		}
		if request.OTP != r.OTP || !time.Now().Before(request.ExpiresAt) {
			return apperr.ErrAuthInvalidOrExpiredOTP
		}

		// Remove older codes too so they cannot become valid again.
		if err := tx.Where("user_id = ?", user.ID).Delete(&LoginRequest{}).Error; err != nil {
			return err
		}

		if r.Name != "" {
			if err := tx.Model(&user).Update("name", r.Name).Error; err != nil {
				return err
			}
		}

		now := time.Now()
		if err := tx.Model(&UserSession{}).Where("user_id = ?", user.ID).
			Update("expires_at", now).Error; err != nil {
			return err
		}

		sessionToken = rand.Text()
		return tx.Create(&UserSession{
			ID:        uuid.New(),
			UserID:    user.ID,
			Token:     sessionToken,
			ExpiresAt: now.Add(30 * 24 * time.Hour),
		}).Error
	})
	if err != nil {
		return "", "", err
	}
	return user.Name, sessionToken, nil
}

// GetMeService returns the authenticated user from the request context.
func GetMeService(c *gin.Context) *User {
	value, _ := c.Get("user")
	user, _ := value.(*User)
	return user
}
