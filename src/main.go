package main

import (
	"fmt"
	"log"
	"os"
	"wallet/src/initializers"
	"wallet/src/pkg/middleware"
	"wallet/src/routes"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func init() {
	initializers.ConnectToDb()
	initializers.SyncDatabase()
	initializers.ConnectToRedis()
	initializers.SyncDatabase()
	initializers.InitValidator()
	initializers.ConnectToMongo()
}

func main() {

	shutdown := initializers.InitTracer()
	defer shutdown()

	logger := initializers.InitLogger()
	defer func() { _ = logger.Sync() }()

	router := gin.New()
	router.Use(otelgin.Middleware(os.Getenv("APPLICATION")))
	router.Use(middleware.LoggerMiddleware(logger))
	router.Use(gin.Logger(), gin.Recovery())

	// swagger
	router.Static("/swagger-ui", "src/docs/swagger-ui")
	router.StaticFile("/swagger/openapi.yaml", "src/docs/openapi/openapi.yaml")

	routes.RegisterRoutes(router)

	server := fmt.Sprintf(
		"%s:%s",
		os.Getenv("SERVER"),
		os.Getenv("PORT"),
	)
	if err := router.Run(server); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
