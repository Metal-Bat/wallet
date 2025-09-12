package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func InputSerializerError(c *gin.Context) {
	c.JSON(http.StatusUnprocessableEntity, gin.H{
		"result":  nil,
		"error":   "unprocessable input",
		"success": false,
		"code":    http.StatusUnprocessableEntity,
	})

}

func AuthError(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"error": "invalid or expired token",
	})
}

func ReturnError(c *gin.Context, response string) {
	c.JSON(http.StatusBadRequest, gin.H{
		"result":  nil,
		"error":   response,
		"success": false,
		"code":    http.StatusBadRequest,
	})

}

func ReturnNotFound(c *gin.Context, response string) {
	c.JSON(http.StatusNotFound, gin.H{
		"result":  nil,
		"error":   response,
		"success": false,
		"code":    http.StatusNotFound,
	})

}

func ReturnSimpleCreateSuccess(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{
		"result":  nil,
		"error":   nil,
		"success": true,
		"code":    http.StatusCreated,
	})

}

func ReturnSimpleSuccess(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"result":  nil,
		"error":   nil,
		"success": true,
		"code":    http.StatusOK,
	})

}
