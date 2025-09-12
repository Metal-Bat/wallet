package routes

import (
	"wallet/src/controllers"
	"wallet/src/pkg/middleware"

	"github.com/gin-gonic/gin"
)

func WalletRoutes(rg *gin.RouterGroup) {
	wallet_router := rg.Group("/wallets")
	wallet_router.GET("get-or-create", middleware.RequireAuth, controllers.GetOrCreateTenantWallet)
}
