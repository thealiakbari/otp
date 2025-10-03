package dto

import (
	"context"

	"github.com/thealiakbari/otp/pkg/common/validation"
)

type SignInRequest struct {
	PhoneNumber string `json:"phoneNumber" validate:"required"`
}

func (c SignInRequest) Validate(ctx context.Context) error {
	return validation.Validate(ctx, c)
}
