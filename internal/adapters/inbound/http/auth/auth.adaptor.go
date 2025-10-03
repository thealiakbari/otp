package poll

import (
	"github.com/gin-gonic/gin"
	service "github.com/thealiakbari/otp/internal/application/auth"
)

type Adaptor struct {
	service.AuthHttpApp
}

func (a Adaptor) RegisterRoutes(r *gin.RouterGroup) {
	apiUser := r.Group("/auth")

	apiUser.POST("sign-in", a.MakeSignInAndSignup())
	apiUser.PUT("verify-otp", a.MakeVerifyOTP())
}
