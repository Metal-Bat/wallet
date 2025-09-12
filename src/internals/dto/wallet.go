package dto

type GetOrCreateTenantWalletEntity struct {
	ApplicationID string `json:"application_id"`
	Tenant        string `json:"tenant"`
}

type GetOrCreateTenantWalletResponse struct {
	Amount int `json:"amount"`
}

type WalletDocument struct {
	UserID        uint   `bson:"user_id"`
	ApplicationID string `bson:"application_id"`
	Tenant        string `bson:"tenant"`
	Amount        int    `bson:"amount"`
}
