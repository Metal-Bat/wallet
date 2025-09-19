package dto

type GetOrCreateTenantWalletEntity struct {
	Application string `json:"application"`
	Name        string `json:"name"`
	Role        string `json:"role"`
}

type GetOrCreateTenantWalletResponse struct {
	Amount int `json:"amount"`
}

type WalletDocument struct {
	UserID        uint   `bson:"user_id"`
	ApplicationID string `bson:"application"`
	Tenant        string `bson:"tenant"`
	Amount        int    `bson:"amount"`
}
