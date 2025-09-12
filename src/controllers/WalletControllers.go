package controllers

import (
	"net/http"
	"wallet/src/internals/dto"
	"wallet/src/internals/models"
	"wallet/src/internals/services"
	"wallet/src/pkg/response"

	"github.com/gin-gonic/gin"
)

func GetOrCreateTenantWallet(c *gin.Context) {
	ctx := c.Request.Context()

	var body dto.GetOrCreateTenantWalletEntity
	if err := c.Bind(&body); err != nil {
		response.InputSerializerError(c)
		return
	}
	user := c.MustGet("user").(models.User)
	Amount, err := services.GetOrCreateTenantWallet(ctx, user, body)
	if err != nil {
		response.ReturnError(c, "filed to get wallet")
		return
	}

	result := dto.GetOrCreateTenantWalletResponse{Amount: Amount}
	c.JSON(http.StatusOK, gin.H{
		"result":  result,
		"error":   nil,
		"success": true,
		"code":    http.StatusOK,
	})
}
