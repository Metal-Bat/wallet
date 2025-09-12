package models

type TransactionType string

const (
	Deposit  TransactionType = "DEPOSIT"
	Withdraw TransactionType = "WITHDRAW"
)

type Wallet struct {
	BaseModel
	TenantID uint            `json:"tenant_id"`
	Tenant   Tenant          `gorm:"foreignKey:TenantID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"tenant"`
	Amount   int             `json:"amount"`
	Type     TransactionType `gorm:"type:text;check:type IN ('DEPOSIT','WITHDRAW')"  json:"type"`
}
