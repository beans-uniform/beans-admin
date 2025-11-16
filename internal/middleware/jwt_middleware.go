package middleware

import (
	"beans/admin/internal/jwt"

	"github.com/gin-gonic/gin"
)

func JWTAuthenticationMiddleware() gin.HandlerFunc {
	return jwt.GlobalManager.AuthMiddleware()
	// return func(c *gin.Context) {
	// 	ctx := c.Request.Context()
	// 	log := logger.FromContext(ctx)

	// 	token, err := jwt.GlobalManager.ExtractTokenFromRequest(c)
	// 	if err != nil {
	// 		log.Errorf("extract token from request: %v", err)
	// 		c.Abort()
	// 		response.ErrorWithStatus(c, http.StatusUnauthorized, errcode.Unauthorized.WithError(err))
	// 		return
	// 	}

	// 	claims, err := jwt.GlobalManager.ValidateAccessToken(token)
	// 	if err != nil {
	// 		log.Errorf("validate access token: %v", err)
	// 		c.Abort()
	// 		response.ErrorWithStatus(c, http.StatusUnauthorized, errcode.Unauthorized.WithError(err))
	// 		return
	// 	}

	// 	// Store claims in context
	// 	// ctx = context.WithValue(ctx, "jwt_claims", claims)
	// 	c.Set("user_id", claims.UserID)
	// 	c.Set("username", claims.Username)
	// 	c.Set("user_type", claims.UserType)
	// 	c.Set("jwt_claims", claims)

	// 	// Store user info in gin context for backward compatibility
	// 	// c.Set("user_id", claims.UserID)
	// 	// c.Set("username", claims.Username)
	// 	// c.Set("user_type", claims.UserType)
	// 	// c.Set("jwt_claims", claims)
	// 	// c.Request = c.Request.WithContext(ctx)

	// 	c.Next()
	// }
}
