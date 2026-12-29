package initializers

import (
	"fmt"
	"log"
	"os"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// A global pointer to the data base, all the functions can use:
var DBptr *gorm.DB

func ConnectToDB() {

	host := os.Getenv("host")
	user := os.Getenv("user")
	password := os.Getenv("password")
	dbname := os.Getenv("dbname")
	port := os.Getenv("port")

	// 	opens based on dsn , object that has advanced settings for the ORM
	DSN := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable", host, user, password, dbname, port)

	var err error

	DBptr, err = gorm.Open( postgres.Open(DSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("the connection to the DB hasn't worked")
	}
	fmt.Println("connected to the DB successfully")
}
