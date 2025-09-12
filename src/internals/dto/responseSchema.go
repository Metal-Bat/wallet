package dto

type BaseResponseSchema struct {
	Error   string `json:"error"`
	Success bool   `json:"success"`
	Code    uint   `json:"code"`
}

type ResponseSchema struct {
	BaseResponseSchema
	Result string  `json:"result"`
}
