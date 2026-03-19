package middlewares

import (
	"commerce/database"
	"commerce/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func PermissionMiddleware(permissionName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		username, exists := c.Get("username")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "Unauthorized",
			})
			return
		}

		var user models.User
		err := database.DB.
			Preload("Roles.Permissions").
			Where("username = ?", username).
			First(&user).Error

		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "User Not Found",
			})
			return
		}

		for _, role := range user.Roles {
			for _, perm := range role.Permissions {
				if perm.Name == permissionName {
					c.Next()
					return
				}
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"code":    http.StatusForbidden,
			"message": "Permission Not Found",
		})
	}
}
