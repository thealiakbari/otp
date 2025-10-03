package pg

import (
	"context"

	"github.com/thealiakbari/otp/internal/domain/user/entity"
	"github.com/thealiakbari/otp/internal/ports/outbound/user"
	"github.com/thealiakbari/otp/pkg/common/db"
)

type UserConfig struct {
	db db.DBWrapper
}

func NewUserRepository(db db.DBWrapper) user.UserRepository {
	return UserConfig{
		db: db,
	}
}

func (u UserConfig) Create(ctx context.Context, in entity.User) (res entity.User, err error) {
	err = db.GormConnection(ctx, u.db.DB).Save(&in).Error
	if err != nil {
		return entity.User{}, err
	}

	return in, nil
}

func (u UserConfig) Update(ctx context.Context, in entity.User) (err error) {
	err = db.GormConnection(ctx, u.db.DB).Save(&in).Error
	if err != nil {
		return err
	}

	return nil
}

func (u UserConfig) FindByIdOrEmpty(ctx context.Context, id string) (res entity.User, err error) {
	err = db.GormConnection(ctx, u.db.DB).Model(&res).Order("created_at desc").Find(&res, "id = ?", id).Limit(1).Error
	if err != nil {
		return entity.User{}, err
	}

	return res, nil
}

func (u UserConfig) FindByIds(ctx context.Context, ids []string) (res []entity.User, err error) {
	err = db.GormConnection(ctx, u.db.DB).Model(&res).Find(&res, "id IN (?)", ids).Error
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (u UserConfig) Purge(ctx context.Context, id string) (err error) {
	err = db.GormConnection(ctx, u.db.DB).Unscoped().Delete(&entity.User{}, "id = ?", id).Error
	if err != nil {
		return err
	}

	return nil
}

func (u UserConfig) Delete(ctx context.Context, id string) (err error) {
	err = db.GormConnection(ctx, u.db.DB).Delete(&entity.User{}, "id = ?", id).Error
	if err != nil {
		return err
	}

	return nil
}

func (u UserConfig) FilterFind(ctx context.Context, query []any, order string, limit int, offset int) (res []entity.User, err error) {
	err = db.GormConnection(ctx, u.db.DB).Model(&res).Order(order).
		Limit(limit).
		Offset(offset).
		Find(&res, query...).Error
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (u UserConfig) FilterCount(ctx context.Context, query []any) (res int64, err error) {
	countQuery := db.GormConnection(ctx, u.db.DB).Model(&entity.User{})
	if len(query) > 1 {
		countQuery = countQuery.Where(query[0], query[1:]...)
	} else if len(query) == 1 {
		countQuery = countQuery.Where(query[0])
	}

	err = countQuery.Count(&res).Error
	if err != nil {
		return 0, err
	}

	return res, nil
}

func (u UserConfig) FindByPhoneNumberOrEmpty(ctx context.Context, phoneNumber string) (res entity.User, err error) {
	err = db.GormConnection(ctx, u.db.DB).Model(&res).Find(&res, "phone_number = ?", phoneNumber).Limit(1).Error
	if err != nil {
		return entity.User{}, err
	}

	return res, nil
}
