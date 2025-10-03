package auth

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

const (
	AuthorizationHeader = "Authorization"
	Bearer              = "Bearer"
)

func parseBearerToken(r *http.Request) (string, error) {
	tokenHeader := r.Header.Get(AuthorizationHeader)
	if tokenHeader == "" {
		return "", errors.New("authorization header is empty")
	}

	splitted := strings.Split(tokenHeader, " ")
	if len(splitted) != 2 {
		return "", fmt.Errorf("invalid authorization header: %s", tokenHeader)
	}

	tokenType := strings.TrimSpace(splitted[0])
	token := strings.TrimSpace(splitted[1])

	if tokenType != Bearer {
		return "", fmt.Errorf("incorrect token type '%s', expecting 'Bearer'", tokenType)
	}

	return token, nil
}
