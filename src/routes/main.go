package routes

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	api_v1 := r.Group("/api/v1")
	UserRoutes(api_v1)
	ApplicationRoutes(api_v1)
	WalletRoutes(api_v1)
}
