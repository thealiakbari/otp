package transform

import (
	"github.com/thealiakbari/otp/internal/application/auth/domain/dto"
)

func ToVerifyOtpResponse(in string) dto.VerifyOtpResponse {
	return dto.VerifyOtpResponse{
		AccessToken: in,
	}
}
