package dto

import (
	"context"

	"github.com/thealiakbari/otp/pkg/common/request"
)

type GetUserRequest struct {
	Ids          []string `form:"ids"`
	Usernames    []string `json:"usernames"`
	PhoneNumbers []string `json:"phoneNumbers"`

	request.Pagination `json:"-"`
}

func (g GetUserRequest) Validate(ctx context.Context) error {
	return nil
}
