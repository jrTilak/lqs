package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	apperr "github.com/jrtilak/lqs/internals/error"
	"github.com/jrtilak/lqs/internals/response"
	"gorm.io/gorm"
)

func requestLoginOTPHandler(c *gin.Context, db *gorm.DB) {
	var req requestLoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrInvalidPayload)
		return
	}

	if err := requestLoginOtpService(db, req); err != nil {
		response.Error(c, apperr.ErrInternalServerError)
		return
	}

	response.Success(c, http.StatusCreated, "We’ve sent a sign-in code to your email. Please check your inbox and spam folder.", nil)
}

func loginHandler(c *gin.Context, db *gorm.DB) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, apperr.ErrInvalidPayload)
		return
	}

	name, sessionToken, err := loginService(db, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	message := "Welcome! You’re logged in."
	if name != "" {
		message = "Welcome, " + name + "! You’re logged in."
	}
	response.Success(c, http.StatusOK, message, gin.H{"name": name, "sessionToken": sessionToken})
}

func getMeHandler(c *gin.Context) {
	user := GetMeService(c)
	if user == nil {
		response.Error(c, apperr.ErrUnauthorized)
		return
	}

	response.Success(c, http.StatusOK, "Profile loaded.", user)
}
