package models

type Application struct {
	BaseModel
	UserID uint   `json:"user_id"`
	User   User   `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"user"`
	Name   string `gorm:"index" json:"name" `
}

type Tenant struct {
	BaseModel
	ApplicationID uint        `json:"application_id"`
	Application   Application `gorm:"foreignKey:ApplicationID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"application"`
	Name          string      `gorm:"index" json:"name"`
	Role          string      `json:"role"`
}
