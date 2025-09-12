package initializers

import "wallet/src/internals/models"

func SyncDatabase() {
	DB.Migrator().AutoMigrate(&models.Group{})
	DB.Migrator().AutoMigrate(&models.User{})

	DB.Migrator().AutoMigrate(&models.Application{})
	DB.Migrator().AutoMigrate(&models.Tenant{})
	DB.Migrator().AutoMigrate(&models.Wallet{})
}
