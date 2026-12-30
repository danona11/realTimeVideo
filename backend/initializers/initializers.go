package initializers

import (
	"fmt"
	"log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"github.com/spf13/viper"
	"realTimeVideo/backend/models"
)


//	DB initializer:

//global pointer to the data base, all the functions can use:
var DBptr *gorm.DB

func ConnectToDB() {

	host := viper.GetString("database.host")
	user := viper.GetString("database.user")
	password := viper.GetString("database.password")
	dbname := viper.GetString("database.name")
	port := viper.GetString("database.port")
	sslmode := viper.GetString("database.sslmode")

	//opens based on dsn , object that has advanced settings for the ORM
	DSN := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s", host, user, password, dbname, port , sslmode)

	var err error

	DBptr, err = gorm.Open( postgres.Open(DSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("the connection to the DB hasn't worked")
	}
	fmt.Println("connected to the DB successfully")
}

//initialize config.yaml file:
func InitYaml() {

	viper.SetConfigFile("config.yaml") //the configuration file name
	viper.SetConfigType("yaml")        //the configuration file type
	viper.AddConfigPath(".")           //the configuration file path

	//read the configuration file
	err := viper.ReadInConfig() // if the configuration file is not found
	if err != nil {
		log.Fatalf("error loading yaml file, %v", err)
	}
}

func Migrate() {
	DBptr.AutoMigrate(&models.Users{})
}

