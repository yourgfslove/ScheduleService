package interceptor

import (
	"context"

	"google.golang.org/grpc/metadata"
)

type ctxKey string

const (
	UserIDKey      ctxKey = "x-user-id"
	UserRoleKey    ctxKey = "x-user-role"
	DormitoryIDKey ctxKey = "x-dormitory-id"
)

// Extract reads metadata (x-user-id, x-user-role, x-dormitory-id) from the
// incoming gRPC context and stores them into context values for downstream use.
func Extract(ctx context.Context) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}
	if v := md.Get("x-user-id"); len(v) > 0 {
		ctx = context.WithValue(ctx, UserIDKey, v[0])
	}
	if v := md.Get("x-user-role"); len(v) > 0 {
		ctx = context.WithValue(ctx, UserRoleKey, v[0])
	}
	if v := md.Get("x-dormitory-id"); len(v) > 0 {
		ctx = context.WithValue(ctx, DormitoryIDKey, v[0])
	}
	return ctx
}

func UserID(ctx context.Context) string {
	v, _ := ctx.Value(UserIDKey).(string)
	return v
}

func UserRole(ctx context.Context) string {
	v, _ := ctx.Value(UserRoleKey).(string)
	return v
}

func DormitoryID(ctx context.Context) string {
	v, _ := ctx.Value(DormitoryIDKey).(string)
	return v
}

// IsCommandantOrAdmin reports whether the role in the context has admin rights.
func IsCommandantOrAdmin(ctx context.Context) bool {
	role := UserRole(ctx)
	return role == "COMMANDANT" || role == "ADMIN"
}
