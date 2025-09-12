package routes

import (
	"wallet/src/controllers"
	"wallet/src/pkg/middleware"

	"github.com/gin-gonic/gin"
)

func UserRoutes(rg *gin.RouterGroup) {
	user_router := rg.Group("/users")
	user_router.POST("sing-up", controllers.SignUp)
	user_router.POST("login", controllers.Login)
	user_router.GET("validate", middleware.RequireAuth, controllers.UserInfo)
}
