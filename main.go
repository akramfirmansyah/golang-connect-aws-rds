package main

import (
	"fmt"

	"github.com/akramfirmansyah/test-aws-storage/database"
	"github.com/akramfirmansyah/test-aws-storage/utils"
)

func init() {
	utils.LoadEnv()
	database.Database()
	database.Migrate()
}

func main() {
	fmt.Println("Hello World!")
}
