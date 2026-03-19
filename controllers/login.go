package controllers

import (
	"commerce/database"
	"commerce/helpers"
	"commerce/models"
	"commerce/structs"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {
	var user models.User
	var req structs.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, structs.ErrorResponse{
			Success: false,
			Message: "Invalid json provided",
			Errors:  helpers.TranslateErrorMessage(err, req),
		})
		return
	}

	if err := database.DB.Preload("Roles").Preload("Roles.Permissions").Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, structs.ErrorResponse{
			Success: false,
			Message: "User does not exist",
			Errors:  map[string]string{"error": "User not found or invalid credentials"},
		})
		return
	}

	if ok := helpers.CheckPasswordHash(req.Password, user.Password); !ok {
		c.JSON(http.StatusBadRequest, structs.ErrorResponse{
			Success: false,
			Message: "Invalid password",
			Errors:  map[string]string{"error": "Invalid password"},
		})
		return
	}

	token, err := helpers.GenerateToken(user.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, structs.ErrorResponse{
			Success: false,
			Message: "Failed to generate token",
		})
		return
	}

	permissionMap := helpers.GetPermissionMap(user.Roles)
	loginResponse := structs.ToUserLoginResponse(user, permissionMap)

	c.JSON(http.StatusOK, structs.SuccessResponse{
		Success: true,
		Message: "Login successfully",
		Data:    structs.LoginResponse{Token: token, User: loginResponse},
	})
}
