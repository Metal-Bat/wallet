package controllers

import (
	"net/http"
	"wallet/src/internals/dto"
	"wallet/src/internals/models"
	"wallet/src/internals/services"
	"wallet/src/pkg/response"
	"wallet/src/pkg/utils"

	"github.com/gin-gonic/gin"
)

func SignUp(c *gin.Context) {
	ctx := c.Request.Context()

	var body dto.SignUpRequestEntity
	if err := c.Bind(&body); err != nil {
		response.InputSerializerError(c)
		return
	}

	err := services.CreateUser(ctx, body)
	if err != nil {
		response.ReturnError(c, "filed to create user")
		return
	}

	response.ReturnSimpleCreateSuccess(c)

}

func Login(c *gin.Context) {
	ctx := c.Request.Context()

	var body dto.LoginRequestEntity
	if err := c.Bind(&body); err != nil {
		response.InputSerializerError(c)
		return
	}

	result, err := services.LoginUser(ctx, body)
	if err != nil {
		response.ReturnError(c, "filed to create user")
		return
	}
	if result.Token == "" {
		response.ReturnError(c, "failed to find user")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result":  result,
		"error":   nil,
		"success": true,
		"code":    http.StatusOK,
	})
}

func UserInfo(c *gin.Context) {
	user := c.MustGet("user").(models.User)
	userInfo := dto.UserInfo{
		ID:           user.ID,
		Mobile:       user.Mobile,
		Email:        user.Email,
		NationalCode: utils.NullStringPtr(user.NationalCode),
		BirthDate:    utils.NullTimePtr(user.BirthDate),
	}
	c.JSON(http.StatusOK, gin.H{
		"result":  userInfo,
		"error":   nil,
		"success": true,
		"code":    http.StatusOK,
	})
}
