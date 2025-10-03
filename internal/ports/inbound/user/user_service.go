package user

import (
	"context"

	"github.com/thealiakbari/otp/internal/domain/user/entity"
)

type UserService interface {
	Create(ctx context.Context, entity entity.User) (res entity.User, err error)
	Update(ctx context.Context, entity entity.User) (res entity.User, err error)
	GetByIdOrEmpty(ctx context.Context, id string) (res entity.User, err error)
	Delete(ctx context.Context, id string) (err error)
	Purge(ctx context.Context, id string) (err error)
	GetByPhoneNumberOrEmpty(ctx context.Context, phoneNumber string) (res entity.User, err error)
}
