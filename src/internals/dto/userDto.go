package dto

import (
	"time"
)

type SignUpRequestEntity struct {
	Mobile       string     `json:"mobile" binding:"mobile"`
	Password     string     `json:"password"`
	Email        string     `json:"email" binding:"required,email"`
	NationalCode *string    `json:"national_code" binding:"national_code"`
	BirthDate    *time.Time `json:"birthdate"`
}

type LoginRequestEntity struct {
	Password string `json:"password"`
	Email    string `json:"email" binding:"required,email"`
}

type JWTEntity struct {
	Token string `json:"token"`
}

type LoginResponse struct {
	BaseResponseSchema
	Result JWTEntity `json:"result"`
}

type UserInfo struct {
	ID           uint       `json:"id"`
	Mobile       string     `json:"mobile"`
	Email        string     `json:"email"`
	NationalCode *string    `json:"national_code"`
	BirthDate    *time.Time `json:"birthdate"`
}

type UserInfoResponseEntity struct {
	BaseResponseSchema
	Result UserInfo `json:"result"`
}
