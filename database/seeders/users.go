package seeders

import (
	"commerce/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedUsers(db *gorm.DB) {
	password, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)

	var adminRole models.Role

	db.Where("name = ?", "admin").First(&adminRole)

	users := []models.User{
		{
			Name:     "Admin Toko",
			Username: "admin",
			Email:    "admin@gmail.com",
			Password: string(password),
			Roles:    []models.Role{adminRole},
		},
	}

	for _, u := range users {
		var user models.User

		if err := db.Where("name = ?", u.Name).First(&user).Error; err != nil {
			db.Create(&u)
		} else {
			db.Model(&user).Updates(models.User{
				Name:     u.Name,
				Email:    u.Email,
				Password: string(password),
			})

			_ = db.Model(&user).Association("Roles").Replace(&u.Roles)
		}
	}
}
