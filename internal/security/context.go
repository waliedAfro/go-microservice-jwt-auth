package security

import (
	"context"

	"go-jwt-auth/internal/models"
)

type contextKey string

const userClaimsKey contextKey = "userClaims"

func SetUserClaims(ctx context.Context, claims *models.CustomClaims) context.Context {
	return context.WithValue(ctx, userClaimsKey, claims)
}

func GetUserClaims(ctx context.Context) (*models.CustomClaims, bool) {
	claims, ok := ctx.Value(userClaimsKey).(*models.CustomClaims)
	return claims, ok
}
