package middlewares

import (
	"commerce/database"
	"commerce/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RoleMiddleware(roleName string) gin.HandlerFunc {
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
			Preload("Roles").
			Where("username=", username).
			First(&user, username.(string)).Error

		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code":    http.StatusUnauthorized,
				"message": "Unauthorized",
			})
			return
		}

		for _, role := range user.Roles {
			if role.Name == roleName {
				c.Next()
				return
			}
		}

		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"code":    http.StatusForbidden,
			"message": "Unauthorized",
		})
	}
}
