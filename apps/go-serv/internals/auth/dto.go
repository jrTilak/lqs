package auth

type requestLoginReq struct {
	Email string `json:"email" binding:"required,email"`
}

type loginReq struct {
	Email string `json:"email" binding:"required,email"`
	OTP   string `json:"otp" binding:"required"`
	Name  string `json:"name"`
}
