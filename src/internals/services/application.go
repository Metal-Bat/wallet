package services

import (
	"context"
	"wallet/src/initializers"
	"wallet/src/internals/dto"
	"wallet/src/internals/models"

	"go.opentelemetry.io/otel"

	"gorm.io/gorm"
)

func CreateApplication(ctx context.Context, entity dto.CreateApplicationEntity) error {
	tracer := otel.Tracer("service")
	_, span := tracer.Start(ctx, "CreateApplication")
	defer span.End()

	application := models.Application{
		User: entity.User,
		Name: entity.Name,
	}
	err := gorm.G[models.Application](initializers.DB).Create(ctx, &application)
	return err
}

func GetApplications(ctx context.Context, user models.User) ([]dto.ApplicationsEntity, error) {
	tracer := otel.Tracer("service")
	_, span := tracer.Start(ctx, "GetApplications")
	defer span.End()

	fetches, err := gorm.G[models.Application](initializers.DB).
		Select("id, name").
		Where("user_id = ?", user.ID).
		Find(ctx)

	applications := make([]dto.ApplicationsEntity, len(fetches))
	for i, fetch := range fetches {
		applications[i] = dto.ApplicationsEntity{
			ID:   fetch.ID,
			Name: fetch.Name,
		}
	}
	return applications, err
}
