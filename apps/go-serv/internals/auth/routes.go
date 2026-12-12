package auth

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func RegisterAuthRoutes(api huma.API, db *gorm.DB) {
	h := handlers{db: db}

	huma.Register(api, huma.Operation{
		OperationID:   "request-login-otp",
		Method:        http.MethodPost,
		Path:          "/login/otp",
		Summary:       "Request a sign-in code",
		Tags:          []string{"Auth"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnprocessableEntity},
	}, h.requestLoginOTP)

	huma.Register(api, huma.Operation{
		OperationID: "login",
		Method:      http.MethodPost,
		Path:        "/login",
		Summary:     "Sign in with an email and code",
		Description: "Use the latest sign-in code. A successful login expires previous sessions.",
		Tags:        []string{"Auth"},
		Errors:      []int{http.StatusUnauthorized, http.StatusUnprocessableEntity},
	}, h.login)

	huma.Register(api, huma.Operation{
		OperationID: "get-me",
		Method:      http.MethodGet,
		Path:        "/me",
		Summary:     "Get your profile",
		Tags:        []string{"Auth"},
		Security:    []map[string][]string{{"sessionToken": {}}},
		Middlewares: huma.Middlewares{RequireAuth(api, db)},
		Errors:      []int{http.StatusUnauthorized},
	}, getMeHandler)
}
