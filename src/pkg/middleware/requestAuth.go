package middleware

import (
	"context"
	"os"
	"time"
	"wallet/src/initializers"
	"wallet/src/internals/models"
	"wallet/src/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.opentelemetry.io/otel"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func RequireAuth(c *gin.Context) {
	ctx := c.Request.Context()
	tracer := otel.Tracer("service")
	_, span := tracer.Start(ctx, "RequireAuth")
	defer span.End()

	tokenString := c.GetHeader("Token")

	logger := initializers.InitLogger()
	defer func() { _ = logger.Sync() }()

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return []byte(os.Getenv("SECRET")), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil {
		logger.Error("JWT_VALIDATION_ERROR", zap.Error(err))
		response.AuthError(c)
		return
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if float64(time.Now().Unix()) > claims["exp"].(float64) {
			response.AuthError(c)
			return
		}

		ctx := context.Background()
		user, err := gorm.G[models.User](initializers.DB).Where("id = ?", claims["user_id"]).First(ctx)
		if err != nil {
			response.AuthError(c)
			return
		}
		c.Set("user", user)

	} else {
		response.AuthError(c)
		return
	}

	c.Next()
}
