package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/shamodhas/flashmart-pro/pkg/constants"
	"github.com/shamodhas/flashmart-pro/pkg/utils" // <--- Import Utils
)

// AuthRequired checks if the user is logged in
func AuthRequired(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		utils.ErrorResponse(c, 401, "Authorization header missing")
		c.Abort()
		return
	}

	// Remove "Bearer " prefix
	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

	// Validate using Utility
	claims, err := utils.ValidateToken(tokenStr)
	if err != nil {
		utils.ErrorResponse(c, 401, "Invalid or Expired Token")
		c.Abort()
		return
	}

	// Set User Data in Context (so Handlers can use it)
	c.Set("userID", claims["sub"])
	c.Set("role", claims["role"])
	
	c.Next()
}

// AdminOnly checks if the logged-in user is an Admin
func AdminOnly(c *gin.Context) {
	roleVal, exists := c.Get("role")
	roleStr, ok := roleVal.(string)

	// Compare role string with the Constant
	if !exists || !ok || roleStr != constants.RoleAdmin.String() {
		utils.ErrorResponse(c, 403, "Access Denied: Admins Only")
		c.Abort()
		return
	}
	
	c.Next()
}