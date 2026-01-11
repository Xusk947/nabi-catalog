package jwt

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"sync"
	"time"

	pb "nabi-catalog/api/proto"
	"nabi-catalog/internal/pkg/config"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type JWTValidator struct {
	publicKey  *rsa.PublicKey
	logger     *zap.Logger
	grpcClient pb.AuthServiceClient
	grpcConn   *grpc.ClientConn
	mu         sync.RWMutex
	cfg        *config.Config
}

type Claims struct {
	UserID pgtype.UUID `json:"user_id"`
	jwt.RegisteredClaims
}

func NewJWTValidator(cfg *config.Config, logger *zap.Logger) (*JWTValidator, error) {
	conn, err := grpc.NewClient(
		cfg.Auth.AuthGRPCAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to auth gRPC: %w", err)
	}

	validator := &JWTValidator{
		logger:     logger,
		grpcClient: pb.NewAuthServiceClient(conn),
		grpcConn:   conn,
		cfg:        cfg,
	}

	if err := validator.fetchPublicKey(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to fetch public key: %w", err)
	}

	go validator.refreshPublicKeyPeriodically()

	logger.Info("JWT validator initialized with gRPC", zap.String("auth_address", cfg.Auth.AuthGRPCAddress))
	return validator, nil
}

func (v *JWTValidator) fetchPublicKey() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := v.grpcClient.GetPublicKey(ctx, &pb.GetPublicKeyRequest{})
	if err != nil {
		return fmt.Errorf("failed to get public key from auth service: %w", err)
	}

	publicKey, err := v.parsePublicKey(resp.PublicKeyPem)
	if err != nil {
		return err
	}

	v.mu.Lock()
	v.publicKey = publicKey
	v.mu.Unlock()

	v.logger.Info("Public key fetched successfully", zap.String("key_id", resp.KeyId))
	return nil
}

func (v *JWTValidator) parsePublicKey(publicKeyPEM string) (*rsa.PublicKey, error) {
	publicBlock, _ := pem.Decode([]byte(publicKeyPEM))
	if publicBlock == nil {
		return nil, errors.New("failed to decode public key PEM")
	}

	publicKey, err := x509.ParsePKCS1PublicKey(publicBlock.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %w", err)
	}

	return publicKey, nil
}

func (v *JWTValidator) refreshPublicKeyPeriodically() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		if err := v.fetchPublicKey(); err != nil {
			v.logger.Error("Failed to refresh public key", zap.Error(err))
		}
	}
}

func (v *JWTValidator) ValidateToken(tokenString string) (*Claims, error) {
	v.mu.RLock()
	publicKey := v.publicKey
	v.mu.RUnlock()

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return publicKey, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid token claims")
}

func (v *JWTValidator) GetPublicKey() *rsa.PublicKey {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.publicKey
}

func (v *JWTValidator) Close() error {
	if v.grpcConn != nil {
		return v.grpcConn.Close()
	}
	return nil
}

var Module = fx.Module(
	"jwt",
	fx.Provide(NewJWTValidator),
	fx.Invoke(func(lc fx.Lifecycle, validator *JWTValidator) {
		lc.Append(fx.Hook{
			OnStop: func(ctx context.Context) error {
				return validator.Close()
			},
		})
	}),
)
