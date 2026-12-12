package auth

import (
	"context"

	apperr "github.com/jrtilak/lqs/internals/error"
	"github.com/jrtilak/lqs/internals/response"
	"gorm.io/gorm"
)

type handlers struct {
	db *gorm.DB
}

func (h handlers) requestLoginOTP(ctx context.Context, input *struct{ Body requestLoginReq }) (*response.MessageOutput, error) {
	if err := requestLoginOtpService(h.db.WithContext(ctx), input.Body); err != nil {
		return nil, response.Error(apperr.ErrInternalServerError)
	}

	out := &response.MessageOutput{}
	out.Body.Success = true
	out.Body.Message = "We’ve sent a sign-in code to your email. Please check your inbox and spam folder."
	return out, nil
}

func (h handlers) login(ctx context.Context, input *struct{ Body loginReq }) (*response.Output[loginData], error) {
	name, sessionToken, err := loginService(h.db.WithContext(ctx), input.Body)
	if err != nil {
		return nil, response.Error(err)
	}

	message := "Welcome! You’re logged in."
	if name != "" {
		message = "Welcome, " + name + "! You’re logged in."
	}
	return response.Success(message, loginData{Name: name, SessionToken: sessionToken}), nil
}

func getMeHandler(ctx context.Context, _ *struct{}) (*response.Output[*User], error) {
	user := GetMeService(ctx)
	if user == nil {
		return nil, response.Error(apperr.ErrUnauthorized)
	}
	return response.Success("Profile loaded.", user), nil
}
