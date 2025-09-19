package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"
	"wallet/src/initializers"
	"wallet/src/internals/dto"
	"wallet/src/internals/models"

	"strconv"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.opentelemetry.io/otel"
	"gorm.io/gorm"
)

func CreateCashKey(ctx context.Context, user models.User, entity dto.GetOrCreateTenantWalletEntity) string {
	tracer := otel.Tracer("service")
	_, span := tracer.Start(ctx, "CreateCashKey")
	defer span.End()

	CacheKey := fmt.Sprintf("USER_%v_APPLICATION_%v_TENANT_%v_ROLE_%v", user.Email, entity.Application, entity.Name, entity.Role)
	return CacheKey
}

func GetWalletFromCache(ctx context.Context, user models.User, entity dto.GetOrCreateTenantWalletEntity) (int, error) {
	tracer := otel.Tracer("service")
	ctx, span := tracer.Start(ctx, "GetWalletFromCache")
	defer span.End()

	CacheKey := CreateCashKey(ctx, user, entity)
	CachedAmount, err := initializers.RedisClient.Get(ctx, CacheKey).Result()
	if err != nil {
		return 0, err
	}
	Amount, err := strconv.Atoi(CachedAmount)
	if err != nil {
		return 0, err
	}
	return Amount, nil
}

func StoreTenantIntoCache(ctx context.Context, user models.User, entity dto.GetOrCreateTenantWalletEntity, amount int) error {
	tracer := otel.Tracer("service")
	_, span := tracer.Start(ctx, "StoreTenantIntoCache")
	defer span.End()

	CacheKey := CreateCashKey(ctx, user, entity)
	err := initializers.RedisClient.Set(ctx, CacheKey, amount, time.Hour*24*3).Err()
	if err != nil {
		panic(err)
	}

	return nil
}

func GetWalletFromDocumentDB(ctx context.Context, user models.User, entity dto.GetOrCreateTenantWalletEntity) (int, error) {
	tracer := otel.Tracer("service")
	ctx, span := tracer.Start(ctx, "GetWalletFromDocumentDB")
	defer span.End()

	var result dto.WalletDocument

	collection := initializers.MongoClient.Database(os.Getenv("MONGO_DB")).Collection("wallets")

	filter := bson.M{
		"user_id":     user.ID,
		"application": entity.Application,
		"tenant":      entity.Name,
		"role":        entity.Role,
	}

	projection := bson.M{
		"amount": 1,
		"_id":    0,
	}

	err := collection.FindOne(
		ctx,
		filter,
		options.FindOne().SetProjection(projection),
	).Decode(&result)

	if err != nil {
		return 0, err
	}

	return result.Amount, nil
}

func StoreTenantIntoDocumentDB(ctx context.Context, user models.User, entity dto.GetOrCreateTenantWalletEntity, amount int) error {
	tracer := otel.Tracer("service")
	_, span := tracer.Start(ctx, "StoreTenantIntoDocumentDB")
	defer span.End()

	collection := initializers.MongoClient.Database(os.Getenv("MONGO_DB")).Collection("wallets")
	doc := bson.M{
		"user_id":     user.ID,
		"application": entity.Application,
		"tenant":      entity.Name,
		"role":        entity.Role,
		"amount":      amount,
	}
	_, err := collection.InsertOne(ctx, doc)
	return err
}

func CheckIfTenantExists(ctx context.Context, user models.User, entity dto.GetOrCreateTenantWalletEntity) (bool, error) {
	tracer := otel.Tracer("service")
	_, span := tracer.Start(ctx, "CheckIfTenantExists")
	defer span.End()

	var result bool

	err := initializers.DB.Raw(`
	SELECT EXISTS(
		SELECT 1
		FROM tenants
		LEFT JOIN applications ON applications.id = tenants.application_id
		WHERE
			tenants.name = ?
			AND tenants.role = ?
			AND applications.name = ?
			AND applications.user_id = ?
	) `,
		entity.Name,
		entity.Role,
		entity.Application,
		user.ID,
	).
		Scan(&result).
		Error

	if err != nil {
		return false, err
	}

	return result, nil

}

func CheckIfApplicationExists(ctx context.Context, user models.User, entity dto.GetOrCreateTenantWalletEntity) (bool, error) {
	tracer := otel.Tracer("service")
	_, span := tracer.Start(ctx, "CheckIfTenantExists")
	defer span.End()

	var result bool

	fmt.Print(entity)

	err := initializers.DB.Raw(`
	SELECT EXISTS (
		SELECT 1
		FROM applications
		WHERE
			applications.name = ?
			AND user_id = ?
	)`,
		entity.Application,
		user.ID,
	).
		Scan(&result).
		Error

	if err != nil {
		return false, err
	}

	return result, nil

}

func FuncGetAmountFromDB(ctx context.Context, user models.User, entity dto.GetOrCreateTenantWalletEntity) (int, error) {
	tracer := otel.Tracer("service")
	_, span := tracer.Start(ctx, "FuncGetAmountFromDB")
	defer span.End()

	var total int

	err := initializers.DB.Raw(`
		SELECT COALESCE(
					SUM(
						CASE
							WHEN wallets.type = 'DEPOSIT' THEN amount
							WHEN wallets.type = 'WITHDRAW' THEN -amount
							ELSE 0
						END
					),
					0
				) AS TOTAL
		FROM wallets
		LEFT JOIN tenants ON tenants.id = wallets.tenant_id
		LEFT JOIN applications ON applications.id = tenants.application_id
		WHERE
			tenants.name = ?
			AND tenants.role = ?
			AND applications.name = ?
			AND applications.user_id = ?
	`,
		entity.Name,
		entity.Role,
		entity.Application,
		user.ID,
	).
		Scan(&total).
		Error

	if err != nil {
		return total, err
	}
	return total, nil
}

func CreateTenant(ctx context.Context, user models.User, entity dto.GetOrCreateTenantWalletEntity) error {
	tracer := otel.Tracer("service")
	_, span := tracer.Start(ctx, "CreateWalletForTenant")
	defer span.End()

	application, err := gorm.G[models.Application](initializers.DB).
		Select("id, name, user_id").
		Where("user_id = ? AND name = ?", user.ID, entity.Application).
		Last(ctx)

	if err != nil {
		return err
	}

	tenant := models.Tenant{
		Application: application,
		Name:        entity.Name,
		Role:        entity.Role,
	}

	err = gorm.G[models.Tenant](initializers.DB).Create(ctx, &tenant)

	if err != nil {
		return err
	}

	return nil
}

func UpdateTenantWallet(ctx context.Context, user models.User, entity dto.GetOrCreateTenantWalletEntity) (int, error) {

	amount, err := FuncGetAmountFromDB(ctx, user, entity)
	if err != nil {
		return 0, err
	}

	err = StoreTenantIntoDocumentDB(ctx, user, entity, amount)
	if err != nil {
		return 0, err
	}

	err = StoreTenantIntoCache(ctx, user, entity, amount)
	if err != nil {
		return 0, err
	}
	return amount, nil
}

func GetOrCreateTenantWallet(ctx context.Context, user models.User, entity dto.GetOrCreateTenantWalletEntity) (int, error) {
	tracer := otel.Tracer("service")
	ctx, span := tracer.Start(ctx, "GetOrCreateTenantWallet")
	defer span.End()

	Amount, err := GetWalletFromCache(ctx, user, entity)
	if err != nil {
		if errors.Is(err, redis.Nil) {

			Amount, err = GetWalletFromDocumentDB(ctx, user, entity)
			if err != nil {
				if err == mongo.ErrNoDocuments {

					CheckApplication, err := CheckIfApplicationExists(ctx, user, entity)

					if err != nil {
						return Amount, err
					}

					if !CheckApplication {
						return Amount, fmt.Errorf("application: %v not found", entity.Application)
					}

					TenantWalletExists, err := CheckIfTenantExists(ctx, user, entity)
					if err != nil {
						return Amount, err
					}

					if !TenantWalletExists {
						err = CreateTenant(ctx, user, entity)
						if err != nil {
							return Amount, err
						}
					}

					Amount, err = UpdateTenantWallet(ctx, user, entity)
					if err != nil {
						return Amount, err
					}

					return Amount, err

				}
				return Amount, err
			}

		}
		return 0, err
	}
	return Amount, err
}
