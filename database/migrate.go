package database

import (
	"fmt"

	"github.com/akramfirmansyah/test-aws-storage/models"
)

func Migrate() {
	DB.AutoMigrate(&models.User{})

	fmt.Println("Success migrated database")
}
