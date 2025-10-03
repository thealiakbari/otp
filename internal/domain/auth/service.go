package user

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/thealiakbari/otp/internal/application/auth/domain/dto"
	authInterface "github.com/thealiakbari/otp/internal/ports/inbound/auth"
	"github.com/thealiakbari/otp/internal/ports/inbound/user"
	"github.com/thealiakbari/otp/pkg/common/auth"
	"github.com/thealiakbari/otp/pkg/common/logger"
	"github.com/thealiakbari/otp/pkg/common/otp"
	appErr "github.com/thealiakbari/otp/pkg/common/response"
	"github.com/thealiakbari/otp/pkg/common/store"
)

type AuthConfig struct {
	Logger        logger.Logger
	UserSvc       user.UserService
	StoreInMemory *store.InMemoryStore
	AuthInfra     auth.AuthInfra
}

type authService struct {
	AuthConfig
}

func NewAuthService(config AuthConfig) authInterface.AuthService {
	u := authService{config}
	u.Logger = config.Logger.ForService(u)
	return u
}

func (a authService) SignIn(ctx context.Context, req dto.SignInRequest) (err error) {
	if err = req.Validate(ctx); err != nil {
		return &appErr.Error{
			ErrCode: 1024,
			Cause:   err,
			Message: err.Error(),
			Class:   appErr.EValidation,
		}
	}

	userEnt, err := a.UserSvc.GetByIdOrEmpty(ctx, req.PhoneNumber)
	if err != nil {
		return &appErr.Error{
			ErrCode: 1024,
			Cause:   err,
			Message: err.Error(),
			Class:   appErr.EConflict,
		}
	}

	if userEnt.Id == uuid.Nil {
		userEnt.PhoneNumber = req.PhoneNumber
		userEnt.Username = req.PhoneNumber

		userEnt, err = a.UserSvc.Create(ctx, userEnt)
		if err != nil {
			a.Logger.MethodErrorf(ctx, req, "Can't create user: %v", err)
			return err
		}
	}

	// Rate limit: max 3 per 10 minutes
	if !a.StoreInMemory.AllowOTPRequest(userEnt.PhoneNumber, 3, 10*time.Minute) {
		return err
	}

	code := otp.GenOTP(6)
	expires := time.Now().Add(2 * time.Minute)
	a.StoreInMemory.SaveOTP(userEnt.PhoneNumber, code, expires)

	return nil
}

func (a authService) VerifyOtp(ctx context.Context, req dto.VerifyOtpRequest) (accessToken string, err error) {
	if err = req.Validate(ctx); err != nil {
		return "", &appErr.Error{
			ErrCode: 1024,
			Cause:   err,
			Message: err.Error(),
			Class:   appErr.EValidation,
		}
	}

	_, ok := a.StoreInMemory.VerifyOTP(req.PhoneNumber, req.OtpCode)
	if !ok {
		return "", &appErr.Error{
			ErrCode: 1024,
			Cause:   err,
			Message: err.Error(),
			Class:   appErr.EUnauthorized,
		}
	}

	userEnt, err := a.UserSvc.GetByPhoneNumberOrEmpty(ctx, req.PhoneNumber)
	if err != nil {
		return "", &appErr.Error{
			ErrCode: 1024,
			Cause:   err,
			Message: err.Error(),
			Class:   appErr.EConflict,
		}
	}

	accessToken, err = a.AuthInfra.GenerateAccessToken(userEnt.Id.String())
	if err != nil {
		return "", &appErr.Error{
			ErrCode: 1024,
			Cause:   err,
			Message: err.Error(),
			Class:   appErr.EConflict,
		}
	}

	return accessToken, nil
}
