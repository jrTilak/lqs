package env

type EnvFlags struct {
	DatabaseURL string `env:"DATABASE_URL" validate:"notblank"`

	LoginOTPExpireInMins int `env:"LOGIN_OTP_EXPIRE_IN_MINS" validate:"min=1,max=153722867"`

	MailHost string `env:"MAIL_HOST" validate:"notblank"`
	MailPort int    `env:"MAIL_PORT" validate:"min=1,max=65535"`
	MailUser string `env:"MAIL_USER" validate:"notblank"`
	MailPass string `env:"MAIL_PASS" validate:"notblank"`
	MailFrom string `env:"MAIL_FROM" validate:"required,email"`
}
