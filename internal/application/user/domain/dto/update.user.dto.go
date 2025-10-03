package dto

import (
	"context"

	"github.com/thealiakbari/otp/pkg/common/validation"
)

type UpdateUserRequest struct {
	Username    string `json:"username" validate:"required"`
	PhoneNumber string `json:"phoneNumber" validate:"required"`
}

func (u UpdateUserRequest) Validate(ctx context.Context) error {
	return validation.Validate(ctx, u)
}
