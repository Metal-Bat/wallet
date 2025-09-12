package controllers

import (
	"net/http"
	"wallet/src/internals/dto"
	"wallet/src/internals/models"
	"wallet/src/internals/services"
	"wallet/src/pkg/response"

	"github.com/gin-gonic/gin"
)

func CreateApplication(c *gin.Context) {
	ctx := c.Request.Context()

	var body dto.CreateApplicationRequestEntity
	if err := c.Bind(&body); err != nil {
		response.InputSerializerError(c)
		return
	}

	user := c.MustGet("user").(models.User)
	entity := dto.CreateApplicationEntity{
		User: user,
		Name: body.Name,
	}

	err := services.CreateApplication(ctx, entity)
	if err != nil {
		response.ReturnError(c, "filed to create user")
		return
	}

	response.ReturnSimpleCreateSuccess(c)
}

func GetApplications(c *gin.Context) {
	ctx := c.Request.Context()

	user := c.MustGet("user").(models.User)
	applications, err := services.GetApplications(ctx, user)
	if err != nil {
		response.ReturnError(c, "filed to fetch applications")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"result":  applications,
		"error":   nil,
		"success": true,
		"code":    http.StatusOK,
	})
}
