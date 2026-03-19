package seeders

import (
	"commerce/models"

	"gorm.io/gorm"
)

func SeedRoles(db *gorm.DB) {
	roles := []models.Role{
		{Name: "admin"},
		{Name: "user"},
	}

	for _, role := range roles {
		db.FirstOrCreate(&role, models.Role{Name: role.Name})

		// Khusus Admin: Assign semua permission KECUALI yang dimulai dengan "customer-"
		if role.Name == "admin" {
			var adminPermissions []models.Permission
			db.Where("name NOT LIKE ?", "customer-%").Find(&adminPermissions)
			_ = db.Model(&role).Association("Permissions").Replace(adminPermissions)
		}

		// Khusus User (Customer): Assign semua permission yang dimulai dengan "customer-"
		if role.Name == "user" {
			var customerPermissions []models.Permission
			db.Where("name LIKE ?", "customer-%").Find(&customerPermissions)
			_ = db.Model(&role).Association("Permissions").Replace(customerPermissions)
		}
	}
}
