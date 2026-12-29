package main

import (
	"realTimeVideo/backend/initializers"
	// "realTimeVideo/backend/middleware"
	"realTimeVideo/backend/controllers"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func init() {
	initializers.InitYaml()
	initializers.LoadEnvVars()
	initializers.ConnectToDB()
	initializers.Migrate()
}

func main() {

	router := gin.Default()
	router.SetTrustedProxies(nil)

	//CORS:
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173" ,"http://localhost:5174"}, 
		AllowMethods:     []string{"POST", "GET", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

//publicRoutes - no need for authentication, so no need for the requireAuth middleware:
	publicRoutes := router.Group("/")
	publicRoutes.POST("/signUp", controllers.SignUpUser)
	publicRoutes.POST("/signIn", controllers.SignInUser)


	//start the app:
	router.Run("localhost:8080")
}