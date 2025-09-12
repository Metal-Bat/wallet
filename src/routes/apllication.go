package routes

import (
	"wallet/src/controllers"
	"wallet/src/pkg/middleware"

	"github.com/gin-gonic/gin"
)

func ApplicationRoutes(rg *gin.RouterGroup) {
	user_router := rg.Group("/applications")
	user_router.POST("", middleware.RequireAuth, controllers.CreateApplication)
	user_router.GET("", middleware.RequireAuth, controllers.GetApplications)
}
