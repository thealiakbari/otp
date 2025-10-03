package user

import (
	"context"

	"github.com/thealiakbari/otp/internal/domain/user/entity"
)

type UserRepository interface {
	Create(ctx context.Context, in entity.User) (res entity.User, err error)
	Update(ctx context.Context, in entity.User) (err error)
	FindByIds(ctx context.Context, ids []string) (res []entity.User, err error)
	FindByIdOrEmpty(ctx context.Context, id string) (res entity.User, err error)
	Purge(ctx context.Context, id string) (err error)
	Delete(ctx context.Context, id string) (err error)
	FilterFind(ctx context.Context, query []any, order string, limit int, offset int) (res []entity.User, err error)
	FilterCount(ctx context.Context, query []any) (res int64, err error)
	FindByPhoneNumberOrEmpty(ctx context.Context, phoneNumber string) (res entity.User, err error)
}
