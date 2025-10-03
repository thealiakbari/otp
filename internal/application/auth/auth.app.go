package service

import (
	"github.com/gin-gonic/gin"
	"github.com/thealiakbari/otp/internal/application/auth/domain/dto"
	"github.com/thealiakbari/otp/internal/application/auth/domain/transform"
	authInterface "github.com/thealiakbari/otp/internal/ports/inbound/auth"
	"github.com/thealiakbari/otp/pkg/common/db"
	"github.com/thealiakbari/otp/pkg/common/logger"
	appErr "github.com/thealiakbari/otp/pkg/common/response"
)

type AuthHttpApp struct {
	authSvc authInterface.AuthService
	db      db.DBWrapper
	log     logger.Logger
}

func NewAuthHttpApp(authSvc authInterface.AuthService, db db.DBWrapper, log logger.Logger) AuthHttpApp {
	return AuthHttpApp{
		db:      db,
		authSvc: authSvc,
		log:     log,
	}
}

// MakeSignInAndSignup
// @Schemes
// @Summary SignIn and Signup
// @Description This api for sign-in and signup
// @Tags auth
// @Accept json
// @Produce json
// @Content-Type application/json
// @Param  body body dto.SignInRequest true "Contains information to set data"
// @Success 204
// @Failure 400  {object}  appErr.ErrSwaggerResponse
// @Failure 401  {object}  appErr.ErrSwaggerResponse
// @Failure 403  {object}  appErr.ErrSwaggerResponse
// @Failure 422  {object}  appErr.ErrValidationSwaggerResponse
// @Failure 500  {object}  appErr.ErrSwaggerResponse
// @Router /auth/sign-in [post]
func (t AuthHttpApp) MakeSignInAndSignup() gin.HandlerFunc {
	return func(ginCtx *gin.Context) {
		var req dto.SignInRequest
		if err := ginCtx.ShouldBindJSON(&req); err != nil {
			t.log.Errorf(ginCtx.Request.Context(), "Fail to bind json: %v", err)
			appErr.HandelError(ginCtx, &appErr.Error{
				Cause:   err,
				Message: err.Error(),
				Class:   appErr.EBadArg,
			})
			return
		}

		if err := req.Validate(ginCtx.Request.Context()); err != nil {
			t.log.MethodErrorf(ginCtx.Request.Context(), req, "Fail to validate request: %v", err)
			appErr.HandelError(ginCtx, &appErr.Error{
				Cause:   err,
				Message: err.Error(),
				Class:   appErr.EValidation,
			})
			return
		}

		tx, ctx, err := db.BeginTx(ginCtx.Request.Context(), t.db.DB)
		if err != nil {
			t.log.MethodErrorf(ctx, req, "Fail to begin transaction: %v", err)
			appErr.HandelError(ginCtx, &appErr.Error{
				Cause:   err,
				Message: err.Error(),
				Class:   appErr.EConflict,
			})
			return
		}

		defer func() {
			if err != nil {
				if err := tx.Rollback().Error; err != nil {
					t.log.MethodErrorf(ctx, req, "Fail to rollback transaction: %v", err)
					appErr.HandelError(ginCtx, &appErr.Error{
						Cause:   err,
						Message: err.Error(),
						Class:   appErr.EConflict,
					})
					return
				}
			}
		}()

		err = t.authSvc.SignIn(ctx, req)
		if err != nil {
			t.log.MethodErrorf(ctx, req, "Fail to sign in: %v", err)
			appErr.HandelError(ginCtx, err)
			return
		}

		if err = tx.Commit().Error; err != nil {
			t.log.MethodErrorf(ctx, req, "Fail to commit transaction: %v", err)
			appErr.HandelError(ginCtx, &appErr.Error{
				Cause:   err,
				Message: err.Error(),
				Class:   appErr.EConflict,
			})
			return
		}

		appErr.NoContentResponse(ginCtx)
	}
}

// MakeVerifyOTP
// @Schemes
// @Summary Verify OTP
// @Description This api for verify otp code
// @Tags auth
// @Accept json
// @Produce json
// @Content-Type application/json
// @Param body body  dto.VerifyOtpRequest true "Contains information to set data"
// @Success 200  {object}  dto.VerifyOtpResponse
// @Failure 400  {object}  appErr.ErrSwaggerResponse
// @Failure 401  {object}  appErr.ErrSwaggerResponse
// @Failure 403  {object}  appErr.ErrSwaggerResponse
// @Failure 422  {object}  appErr.ErrValidationSwaggerResponse
// @Failure 500  {object}  appErr.ErrSwaggerResponse
// @Router /auth/verify-otp [post]
func (t AuthHttpApp) MakeVerifyOTP() gin.HandlerFunc {
	return func(ginCtx *gin.Context) {
		var req dto.VerifyOtpRequest
		if err := ginCtx.ShouldBindJSON(&req); err != nil {
			t.log.MethodErrorf(ginCtx.Request.Context(), req, "Fail to bind json: %v", err)
			appErr.HandelError(ginCtx, &appErr.Error{
				Cause:   err,
				Message: err.Error(),
				Class:   appErr.EBadArg,
			})
			return
		}
		if err := req.Validate(ginCtx.Request.Context()); err != nil {
			t.log.MethodErrorf(ginCtx.Request.Context(), req, "Fail to validate request: %v", err)
			appErr.HandelError(ginCtx, &appErr.Error{
				Cause:   err,
				Message: err.Error(),
				Class:   appErr.EValidation,
			})
			return
		}

		tx, ctx, err := db.BeginTx(ginCtx.Request.Context(), t.db.DB)
		if err != nil {
			t.log.MethodErrorf(ctx, req, "Fail to begin transaction: %v", err)
			appErr.HandelError(ginCtx, &appErr.Error{
				Cause:   err,
				Message: err.Error(),
				Class:   appErr.EConflict,
			})
			return
		}

		defer func() {
			if err != nil {
				if err := tx.Rollback().Error; err != nil {
					t.log.MethodErrorf(ctx, req, "Fail to rollback transaction: %v", err)
					appErr.HandelError(ginCtx, &appErr.Error{
						Cause:   err,
						Message: err.Error(),
						Class:   appErr.EConflict,
					})
					return
				}
			}
		}()

		resp, err := t.authSvc.VerifyOtp(ctx, req)
		if err != nil {
			t.log.MethodErrorf(ctx, req, "Fail to verify OTP: %v", err)
			appErr.HandelError(ginCtx, err)
			return
		}

		if err = tx.Commit().Error; err != nil {
			t.log.MethodErrorf(ctx, req, "Fail to commit transaction: %v", err)
			appErr.HandelError(ginCtx, &appErr.Error{
				Cause:   err,
				Message: err.Error(),
				Class:   appErr.EConflict,
			})
			return
		}

		appErr.OKResponse(ginCtx, transform.ToVerifyOtpResponse(resp))
	}
}
