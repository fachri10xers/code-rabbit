package servicemodel

type EmailBase struct {
	Email string `json:"email" binding:"required"`
}

type PasswordBase struct {
	Password string `json:"password" binding:"required"`
}

type OTPCodeBase struct {
	Code string `json:"otp" binding:"required"`
}

type UpdatePasswordRequest = PasswordBase

type EmailRegisterRequest struct {
	EmailBase
	PasswordBase
	Username string `json:"username"`
}

type EmailInviteRequest struct {
	EmailBase
	Username string `json:"username"`
	AuthLink string `json:"auth_link"`
}

type EmailVerifyRequest = OTPCodeBase

type ForgetPasswordVerifyRequest struct {
	OTPCodeBase
	EmailBase
}

type VerifyOTPWithUsernameRequest struct {
	OTPCodeBase
	EmailBase
	Username string `json:"username" binding:"required"`
}

type EmailLoginRequest struct {
	EmailBase
	PasswordBase
}

type UsernameLoginRequest struct {
	Username string `json:"username"`
	PasswordBase
}

type EmailAuthResponse struct {
	Username        string `json:"username"`
	IsEmailVerified bool   `json:"is_email_verified"`
}

type EmailLoginResponse struct {
	AuthResponse
	IsEmailVerified bool `json:"is_email_verified"`
}

type EmailRegisterResponse struct {
	EmailLoginResponse
	UID string `json:"uid"`
}

type EmailResendOTPRequest = EmailBase

type GetAuthForEmailRequest struct {
	Email string `json:"email" binding:"required"`
}
