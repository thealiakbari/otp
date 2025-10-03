package user

import (
	"context"
	"errors"

	"github.com/thealiakbari/otp/internal/domain/user/entity"
	todoInterface "github.com/thealiakbari/otp/internal/ports/inbound/user"
	"github.com/thealiakbari/otp/internal/ports/outbound/user"
	"github.com/thealiakbari/otp/pkg/common/logger"
)

type UserConfig struct {
	Logger   logger.Logger
	UserRepo user.UserRepository
}

type userService struct {
	UserConfig
}

func NewUserService(config UserConfig) todoInterface.UserService {
	u := userService{config}
	u.Logger = config.Logger.ForService(u)
	return u
}

func (u userService) Create(ctx context.Context, req entity.User) (res entity.User, err error) {
	if err = req.Validate(ctx); err != nil {
		u.Logger.Warnf(ctx, "validation error:%v", err)
		return entity.User{}, err
	}

	userEntity, err := u.UserRepo.Create(ctx, req)
	if err != nil {
		u.Logger.Errorf(ctx, "Cannot create user item: %v", err)
		return entity.User{}, err
	}

	return userEntity, nil
}

func (u userService) Update(ctx context.Context, req entity.User) (res entity.User, err error) {
	if err = req.Validate(ctx); err != nil {
		u.Logger.Warnf(ctx, "validation error:%v", err)
		return entity.User{}, err
	}

	err = u.UserRepo.Update(ctx, req)
	if err != nil {
		return entity.User{}, err
	}

	return req, nil
}

func (u userService) GetByIdOrEmpty(ctx context.Context, id string) (res entity.User, err error) {
	if id == "" {
		err = errors.New("id must not be empty")
		return entity.User{}, err
	}

	userEntity, err := u.UserRepo.FindByIdOrEmpty(ctx, id)
	if err != nil {
		return entity.User{}, err
	}

	return userEntity, nil
}

func (u userService) Purge(ctx context.Context, id string) (err error) {
	if id == "" {
		err := errors.New("id must not be empty")
		return err
	}

	err = u.UserRepo.Purge(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

func (u userService) Delete(ctx context.Context, id string) (err error) {
	if id == "" {
		err := errors.New("id must not be empty")
		return err
	}

	err = u.UserRepo.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

func (u userService) GetByPhoneNumberOrEmpty(ctx context.Context, phoneNumber string) (res entity.User, err error) {
	if phoneNumber == "" {
		err := errors.New("phoneNumber must not be empty")
		return entity.User{}, err
	}

	userEntity, err := u.UserRepo.FindByPhoneNumberOrEmpty(ctx, phoneNumber)
	if err != nil {
		return entity.User{}, err
	}

	return userEntity, nil
}
