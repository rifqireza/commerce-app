package controllers

import (
	"commerce/database"
	"commerce/helpers"
	"commerce/models"
	"commerce/structs"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {
	var req structs.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, structs.ErrorResponse{
			Message: "Validation Error",
			Success: false,
			Errors:  helpers.TranslateErrorMessage(err, req),
		})
		return
	}

	var existingUser models.User
	if err := database.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusBadRequest, structs.ErrorResponse{
			Message: "Email already registered",
			Success: false,
			Errors:  map[string]string{"email": "Email already registered"},
		})
		return
	}

	hashedPassword, err := helpers.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, structs.ErrorResponse{
			Message: "Failed to hash password",
			Success: false,
		})
		return
	}

	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Username: helpers.Slugify(req.Name),
		Password: hashedPassword,
	}

	var role models.Role
	if err := database.DB.First(&role, "name = ?", "user").Error; err != nil {
		c.JSON(http.StatusInternalServerError, structs.ErrorResponse{
			Success: false,
			Message: "Role 'user' not found",
		})
		return
	}

	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, structs.ErrorResponse{
			Success: false,
			Message: "Failed to create user",
		})
		return
	}
	database.DB.Model(&user).Association("Permissions").Append(&role.Permissions)

	c.JSON(http.StatusOK, structs.SuccessResponse{
		Success: true,
		Message: "Registration successfully",
		Data:    user,
	})
}
