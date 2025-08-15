package middleware

import (
	"net/http"
	"strings"

	"task-tracker-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type UserInfo struct {
	UserID   uint     `json:"user_id"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		// Check if header starts with "Bearer "
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		// Extract token
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// Parse and validate token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(utils.GetJWTSecret()), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// Extract claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			c.Abort()
			return
		}

		// Convert roles from []interface{} to []string
		rolesInterface := claims["roles"].([]interface{})
		roles := make([]string, len(rolesInterface))
		for i, role := range rolesInterface {
			roles[i] = role.(string)
		}

		userInfo := UserInfo{
			UserID:   uint(claims["user_id"].(float64)),
			Username: claims["username"].(string),
			Roles:    roles,
		}

		c.Set("user_info", userInfo)
		c.Next()
	}
}

func RequireRoleMiddleware(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userInfo, ok := GetUserInfo(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		for _, r := range userInfo.Roles {
			if r == role {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied. " + role + " role required"})
		c.Abort()
	}
}

func GetUserInfo(c *gin.Context) (UserInfo, bool) {
	value, exists := c.Get("user_info")
	if !exists {
		return UserInfo{}, false
	}
	return value.(UserInfo), true
}
