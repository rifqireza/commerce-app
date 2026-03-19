package seeders

import (
	"commerce/database"
	"log"
)

func Seed() {
	db := database.DB
	if db == nil {
		log.Println("Database not initialized")
		return
	}
	log.Println("Seeding database")

	log.Println("Seeding Permissions")
	SeedPermissions(db)

	log.Println("Seeding Roles")
	SeedRoles(db)

	log.Println("Seeding Users")
	SeedUsers(db)

	log.Println("Seeding Success")
}
