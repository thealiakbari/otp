package dto

import (
	"context"

	"github.com/thealiakbari/otp/pkg/common/validation"
)

type CreateUserRequest struct {
	Username    string `json:"username" validate:"required"`
	PhoneNumber string `json:"phoneNumber" validate:"required"`
}

func (c CreateUserRequest) Validate(ctx context.Context) error {
	return validation.Validate(ctx, c)
}
