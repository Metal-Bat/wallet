package services

import (
	"context"
	"database/sql"
	"os"
	"time"
	"wallet/src/initializers"
	"wallet/src/internals/dto"
	"wallet/src/internals/models"

	"github.com/golang-jwt/jwt/v5"
	"go.opentelemetry.io/otel"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func HashUserPassword(ctx context.Context, password string) (string, error) {
	tracer := otel.Tracer("service")
	_, span := tracer.Start(ctx, "HashUserPassword")
	defer span.End()

	hashed_password, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		return "", err
	}
	return string(hashed_password), nil
}

func CreateJWT(ctx context.Context, user models.User) (dto.JWTEntity, error) {
	tracer := otel.Tracer("service")
	_, span := tracer.Start(ctx, "CreateJWT")
	defer span.End()

	type MyClaims struct {
		UserID uint   `json:"user_id"`
		Email  string `json:"email"`
		jwt.RegisteredClaims
	}

	IssuedAt := jwt.NewNumericDate(time.Now())
	Issuer := os.Getenv("APPLICATION")
	JWTSecret := os.Getenv("SECRET")

	claims := MyClaims{
		UserID: user.ID,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  IssuedAt,
			Issuer:    Issuer,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(JWTSecret))
	if err != nil {
		log := initializers.InitLogger()
		defer func() { _ = log.Sync() }()
		log.Fatal("JWT_SIGNING_ERROR", zap.Error(err))
		return dto.JWTEntity{}, err
	}

	JWT := dto.JWTEntity{
		Token: signedToken,
	}
	return JWT, nil
}

func CreateUser(ctx context.Context, entity dto.SignUpRequestEntity) error {
	tracer := otel.Tracer("service")
	ctx, span := tracer.Start(ctx, "CreateUser")
	defer span.End()

	password, err := HashUserPassword(ctx, entity.Password)
	if err != nil {
		log := initializers.InitLogger()
		defer func() { _ = log.Sync() }()
		log.Fatal("HASHING_PASSWORD_FACED_ERROR", zap.Error(err))
		return err
	}

	user := models.User{
		Mobile:   entity.Mobile,
		Password: password,
		Email:    entity.Email,
		NationalCode: sql.NullString{
			String: *entity.NationalCode,
			Valid:  entity.NationalCode != nil,
		},
		BirthDate: sql.NullTime{
			Time:  *entity.BirthDate,
			Valid: entity.BirthDate != nil,
		},
	}

	err = gorm.G[models.User](initializers.DB).Create(ctx, &user)

	if err != nil {
		log := initializers.InitLogger()
		defer func() { _ = log.Sync() }()
		log.Fatal("USER_CREATION_FATAL_ERROR", zap.Error(err))
		return err
	}
	return nil
}

func LoginUser(ctx context.Context, entity dto.LoginRequestEntity) (dto.JWTEntity, error) {
	tracer := otel.Tracer("service")
	ctx, span := tracer.Start(ctx, "CreateJWT")
	defer span.End()

	user, err := gorm.G[models.User](initializers.DB).
		Select("id, email, password").
		Where("email = ?", entity.Email).
		Last(ctx)

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return dto.JWTEntity{}, nil
		}

		log := initializers.InitLogger()
		defer func() { _ = log.Sync() }()
		log.Fatal("QUERY_ERROR", zap.Error(err))
		return dto.JWTEntity{}, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(entity.Password))
	if err != nil {
		return dto.JWTEntity{}, err
	}

	result, err := CreateJWT(ctx, user)
	if err != nil {
		log := initializers.InitLogger()
		defer func() { _ = log.Sync() }()
		log.Fatal("USER_NOT_FOUND", zap.Error(err))
		return dto.JWTEntity{}, err
	}

	return result, nil
}
