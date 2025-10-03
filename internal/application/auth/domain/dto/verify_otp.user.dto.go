package dto

import (
	"context"

	"github.com/thealiakbari/otp/pkg/common/request"
	"github.com/thealiakbari/otp/pkg/common/validation"
)

type VerifyOtpRequest struct {
	PhoneNumber string `json:"phoneNumber" validate:"required"`
	OtpCode     string `json:"otpCode" validate:"required"`

	request.Pagination `json:"-"`
}

func (c VerifyOtpRequest) Validate(ctx context.Context) error {
	return validation.Validate(ctx, c)
}

type VerifyOtpResponse struct {
	AccessToken string `json:"accessToken"`
}
