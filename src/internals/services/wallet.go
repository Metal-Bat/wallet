package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"wallet/src/initializers"
	"wallet/src/internals/dto"
	"wallet/src/internals/models"

	"strconv"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.opentelemetry.io/otel"
)

func CreateCashKey(ctx context.Context, user models.User, entity dto.GetOrCreateTenantWalletEntity) string {
	tracer := otel.Tracer("service")
	_, span := tracer.Start(ctx, "CreateCashKey")
	defer span.End()

	CacheKey := fmt.Sprintf("USER_%v_APPLICATION_%v_TENANT_%v", user.Email, entity.ApplicationID, entity.Tenant)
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

func GetWalletFromDocumentDB(ctx context.Context, user models.User, entity dto.GetOrCreateTenantWalletEntity) (int, error) {
	tracer := otel.Tracer("service")
	ctx, span := tracer.Start(ctx, "GetWalletFromDocumentDB")
	defer span.End()

	var result dto.WalletDocument

	Collection := initializers.MongoClient.Database(os.Getenv("MONGO_DB")).Collection("wallets")

	filter := bson.M{
		"user_id":        user.ID,
		"application_id": entity.ApplicationID,
		"tenant":         entity.Tenant,
	}

	projection := bson.M{
		"amount": 1,
		"_id":    0,
	}

	err := Collection.FindOne(
		ctx,
		filter,
		options.FindOne().SetProjection(projection),
	).Decode(&result)

	if err != nil {
		return 0, err
	}

	return result.Amount, nil
}

func GetOrCreateTenantWallet(ctx context.Context, user models.User, entity dto.GetOrCreateTenantWalletEntity) (int, error) {
	tracer := otel.Tracer("service")
	ctx, span := tracer.Start(ctx, "GetOrCreateTenantWallet")
	defer span.End()

	Amount, err := GetWalletFromCache(ctx, user, entity)
	if err != nil {
		if errors.Is(err, redis.Nil) {

			Amount, err = GetWalletFromDocumentDB(ctx, user, entity)
			if err == mongo.ErrNoDocuments {
				return 0, err
			}

			return Amount, err

		}
		return 0, err
	}
	return Amount, err
}
