package initializers

import (
	"realTimeVideo/backend/models"
)

func Migrate() {
	DBptr.AutoMigrate(&models.UsersModel{})
}
