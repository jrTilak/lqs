package auth

type requestLoginReq struct {
	Email string `json:"email" format:"email" example:"alex@example.com" doc:"Email address for the sign-in code."`
}

type loginReq struct {
	Email string `json:"email" format:"email" example:"alex@example.com"`
	OTP   string `json:"otp" pattern:"^[0-9]{6}$" example:"012345" doc:"The latest six-digit sign-in code."`
	Name  string `json:"name,omitempty" example:"Alex" doc:"Optional display name. Omit to keep your current name."`
}

type loginData struct {
	Name         string `json:"name" example:"Alex"`
	SessionToken string `json:"sessionToken" doc:"Send this token in the Authorization header using the Bearer scheme."`
}
