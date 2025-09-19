package dto

import "wallet/src/internals/models"

type CreateApplicationRequestEntity struct {
	Name string `json:"name"`
}

type CreateApplicationEntity struct {
	User models.User `json:"user"`
	Name string      `json:"name"`
}

type ApplicationsEntity struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type ApplicationsResponse struct {
	BaseResponseSchema
	Result []ApplicationsEntity `json:"result"`
}

type CreateTenant struct {
	ApplicationID uint   `bson:"application_id"`
	Name          string `bson:"name"`
	Role          string `json:"role"`
}
