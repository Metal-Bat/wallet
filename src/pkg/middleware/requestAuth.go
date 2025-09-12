package middleware

import (
	"context"
	"net/http"
	"os"
	"time"
	"wallet/src/initializers"
	"wallet/src/internals/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func RequireAuth(c *gin.Context) {

	tokenString := c.GetHeader("Token")

	logger := initializers.InitLogger()
	defer logger.Sync()

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return []byte(os.Getenv("SECRET")), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil {
		logger.Fatal("JWT_VALIDATION_ERROR", zap.Error(err))
		c.AbortWithStatus(http.StatusUnauthorized)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		if float64(time.Now().Unix()) > claims["exp"].(float64) {
			c.AbortWithStatus(http.StatusUnauthorized)
		}

		ctx := context.Background()
		user, err := gorm.G[models.User](initializers.DB).Where("id = ?", claims["user_id"]).First(ctx)
		if err != nil {
			c.AbortWithStatus(http.StatusUnauthorized)
		}
		c.Set("user", user)

	} else {
		c.AbortWithStatus(http.StatusUnauthorized)
	}

	c.Next()
}
