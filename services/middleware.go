package services

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware untuk verify JWT token
// Gunakan di protected routes: router.GET("/api/route", AuthMiddleware(), ControllerFunction)
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status":  false,
				"message": "Missing authorization header",
			})
			c.Abort()
			return
		}

		// Extract token dari header
		tokenString := ExtractTokenFromHeader(authHeader)
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status":  false,
				"message": "Invalid authorization header format (use 'Bearer <token>')",
			})
			c.Abort()
			return
		}

		// Validate token
		claims, err := ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status":  false,
				"message": "Invalid or expired token: " + err.Error(),
			})
			c.Abort()
			return
		}

		// Store claims dalam context untuk diakses di controller
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)

		// Continue ke next handler
		c.Next()
	}
}

// AdminMiddleware untuk verify JWT + admin role
// Gunakan di admin-only routes: router.GET("/api/admin", AdminMiddleware(), ControllerFunction)
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// First, verify token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status":  false,
				"message": "Missing authorization header",
			})
			c.Abort()
			return
		}

		tokenString := ExtractTokenFromHeader(authHeader)
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status":  false,
				"message": "Invalid authorization header format",
			})
			c.Abort()
			return
		}

		claims, err := ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status":  false,
				"message": "Invalid or expired token",
			})
			c.Abort()
			return
		}

		// Check role
		if claims.Role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{
				"status":  false,
				"message": "Access denied: Admin role required",
			})
			c.Abort()
			return
		}

		// Store claims dalam context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)

		c.Next()
	}
}
