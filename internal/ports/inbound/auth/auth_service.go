package user

import (
	"context"

	"github.com/thealiakbari/otp/internal/application/auth/domain/dto"
)

type AuthService interface {
	SignIn(ctx context.Context, req dto.SignInRequest) (err error)
	VerifyOtp(ctx context.Context, req dto.VerifyOtpRequest) (accessToken string, err error)
}
