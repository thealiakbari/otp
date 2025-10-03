package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/thealiakbari/otp/pkg/common/config"
	"github.com/thealiakbari/otp/pkg/common/logger"
)

type AuthInfra interface {
	GenerateAccessToken(userId string) (accessToken string, err error)
	VerifyAccessToken(req *http.Request) (res ClaimsModel, err error)
}

type ClaimsModel struct {
	jwt.StandardClaims
	Id string `json:"id"`
}

type authInfra struct {
	cfgAuth config.Auth
	log     logger.InfraLogger
}

func NewAuthInfra(log logger.Logger, cfgAuth config.Auth) AuthInfra {
	return authInfra{
		cfgAuth: cfgAuth,
		log:     log.CloneAsInfra().ForService(authInfra{}),
	}
}

func (a authInfra) GenerateAccessToken(userId string) (accessToken string, err error) {
	claims := jwt.MapClaims{
		"authorized": true,
		"id":         userId,
		"iat":        time.Now().Unix(),
		"exp":        time.Now().Add(time.Minute * a.cfgAuth.TTL.Duration()).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(a.cfgAuth.JWTSecretKey))
}

func (a authInfra) VerifyAccessToken(req *http.Request) (ClaimsModel, error) {
	token, err := parseBearerToken(req)
	if err != nil {
		a.log.Error("failed to parse bearer token", logger.Error(err))
		return ClaimsModel{}, err
	}

	var claims ClaimsModel
	t, err := jwt.ParseWithClaims(
		strings.TrimSpace(token),
		&claims,
		func(token *jwt.Token) (interface{}, error) {
			return []byte(a.cfgAuth.JWTSecretKey), nil
		})
	if err != nil {
		a.log.Error("jwt parse failed", logger.String("token", token), logger.Error(err))
		return ClaimsModel{}, err
	}

	if !t.Valid {
		err = errors.New("token is invalid")
		a.log.Error("token is invalid", logger.Error(err))
		return ClaimsModel{}, err
	}

	return claims, nil
}
