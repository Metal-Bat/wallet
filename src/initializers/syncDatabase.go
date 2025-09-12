package initializers

import (
	"log"
	"wallet/src/internals/models"
)

func SyncDatabase() {
	if err := DB.Migrator().AutoMigrate(&models.Group{}); err != nil {
		log.Fatalf("migration failed for %T: %v", &models.Group{}, err)
	}

	if err := DB.Migrator().AutoMigrate(&models.User{}); err != nil {
		log.Fatalf("migration failed for %T: %v", &models.User{}, err)
	}

	if err := DB.Migrator().AutoMigrate(&models.Application{}); err != nil {
		log.Fatalf("migration failed for %T: %v", &models.Application{}, err)
	}

	if err := DB.Migrator().AutoMigrate(&models.Tenant{}); err != nil {
		log.Fatalf("migration failed for %T: %v", &models.Tenant{}, err)
	}

	if err := DB.Migrator().AutoMigrate(&models.Wallet{}); err != nil {
		log.Fatalf("migration failed for %T: %v", &models.Wallet{}, err)
	}

}
