package logger

import (
	"context"
	"strconv"

	"go.uber.org/zap"
)

type contextKey string

const (
	traceIDKey  contextKey = "trace_id"
	userIDKey   contextKey = "user_id"
	userNameKey contextKey = "username"
	claimsKey   contextKey = "claims"
	authTypeKey contextKey = "auth_type"
	loggerKey   contextKey = "logger"
)

// WithTraceID adds traceID to context and returns a new context with logger
func WithTraceID(ctx context.Context, traceID string) context.Context {
	// Add traceID to context
	ctx = context.WithValue(ctx, traceIDKey, traceID)

	// Get existing logger or create new one
	logger := FromContext(ctx)

	// Add traceID to logger
	logger = &Logger{
		SugaredLogger: logger.With(zap.String(string(traceIDKey), traceID)),
	}

	// Add logger to context
	return context.WithValue(ctx, loggerKey, logger)
}

func WithTraceIDLogger(logger *Logger, traceID string) *Logger {
	return &Logger{
		SugaredLogger: logger.With(zap.String(string(traceIDKey), traceID)),
	}
}

// WithUserID adds userID to context and returns a new context with logger
func WithUserID(ctx context.Context, userID string) context.Context {
	// Add userID to context
	ctx = context.WithValue(ctx, userIDKey, userID)

	// Get existing logger or create new one
	logger := FromContext(ctx)

	// Add userID to logger
	logger = &Logger{
		SugaredLogger: logger.With(zap.String(string(userIDKey), userID)),
	}

	// Add logger to context
	return context.WithValue(ctx, loggerKey, logger)
}

func WithAuthInfo(ctx context.Context, userID string, userName string, authType string) context.Context {
	// Add userID to context
	if userID != "" {
		ctx = context.WithValue(ctx, userIDKey, userID)
	}

	// Add userName to context
	if userName != "" {
		ctx = context.WithValue(ctx, userNameKey, userName)
	}

	// Add authType to context
	if authType != "" {
		ctx = context.WithValue(ctx, authTypeKey, authType)
	}

	// Add claims to context
	// if claims != nil {
	// 	jsonClaims, err := json.Marshal(claims)
	// 	if err != nil {
	// 		return ctx
	// 	}
	// 	ctx = context.WithValue(ctx, claimsKey, string(jsonClaims))
	// }

	// Get existing logger or create new one
	logger := FromContext(ctx)

	// Add authType to logger
	logger = &Logger{
		SugaredLogger: logger.With(zap.String(string(authTypeKey), string(authType)), zap.String(string(userIDKey), userID)),
	}

	// Add logger to context
	return context.WithValue(ctx, loggerKey, logger)
}

// WithContext adds both traceID and userID to context
func WithContext(ctx context.Context, traceID string, userID string) context.Context {
	// Add traceID first
	ctx = WithTraceID(ctx, traceID)
	// Then add userID
	return WithUserID(ctx, userID)
}

// FromContext retrieves logger from context
func FromContext(ctx context.Context) *Logger {
	if l, ok := ctx.Value(loggerKey).(*Logger); ok {
		return l
	}
	return DefaultLogger
}

// GetTraceID gets traceID from context
func GetTraceID(ctx context.Context) string {
	if traceID, ok := ctx.Value(traceIDKey).(string); ok {
		return traceID
	}
	return ""
}

// GetUserID gets userID from context
func GetUserID(ctx context.Context) string {
	if userID, ok := ctx.Value(userIDKey).(string); ok {
		return userID
	}
	return ""
}

// func GetClaimsString(ctx context.Context) string {
// 	if claims, ok := ctx.Value(claimsKey).(string); ok {
// 		return claims
// 	}
// 	return ""
// }

func GetUserName(ctx context.Context) string {
	if userName, ok := ctx.Value(userNameKey).(string); ok {
		return userName
	}
	return ""
}

func GetUserIDUint64(ctx context.Context) uint64 {
	if userID, ok := ctx.Value(userIDKey).(string); ok {
		userIDUint64, err := strconv.ParseUint(userID, 10, 64)
		if err != nil {
			return 0
		}
		return userIDUint64
	}
	return 0
}

func GetAuthType(ctx context.Context) string {
	if authType, ok := ctx.Value(authTypeKey).(string); ok {
		return authType
	}
	return "unknown"
}
