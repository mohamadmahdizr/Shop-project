package resolver

import (
	"context"
	"errors"
)

var (
	ErrorUnauthorized = errors.New("unauthorized")
)

const (
	adminRole = "admin"
)

func GetUserIDFromContext(ctx context.Context) (uint, error) {
	userID := ctx.Value("user_id")
	if userID == nil {
		return 0, ErrorUnauthorized
	}
	if id, ok := userID.(uint); ok {
		return id, nil
	}
	return 0, ErrorUnauthorized
}

func GetUserRoleFromContext(ctx context.Context) (string, error) {
	role := ctx.Value("user_role")
	if role == nil {
		return "", ErrorUnauthorized
	}
	if user_role, ok := role.(string); ok {
		return user_role, nil
	}
	return "", ErrorUnauthorized
}

func IsAdminFromContext(ctx context.Context) bool {
	role, err := GetUserRoleFromContext(ctx)
	if err != nil {
		return false
	}
	return role == adminRole
}
