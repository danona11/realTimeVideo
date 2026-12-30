package main

import (
	"fmt"
	"realTimeVideo/backend/initializers"
	// "realTimeVideo/backend/middleware"
	"realTimeVideo/backend/controllers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func init() {
	initializers.InitYaml()
	initializers.ConnectToDB()
	initializers.Migrate()
}

func main() {

	router := gin.Default()
	router.SetTrustedProxies(nil)

	//CORS:
	router.Use(cors.New(cors.Config{
		AllowOrigins:     viper.GetStringSlice("frontend.possible_api_call_url"), 
		AllowMethods:     viper.GetStringSlice("frontend.possible_api_call_methods"),
		AllowHeaders:     viper.GetStringSlice("frontend.possible_api_call_headers"),
		ExposeHeaders:    viper.GetStringSlice("frontend.possible_api_call_expose_headers"),
		AllowCredentials: viper.GetBool("frontend.allow_credentials"),
	}))

//publicRoutes - no need for authentication, so no need for the requireAuth middleware:
	publicRoutes := router.Group("/")
	publicRoutes.POST("/sign-up", controllers.SignUpUser)
	publicRoutes.POST("/sign-in", controllers.SignInUser)

	backend_url := viper.GetString("backend.url")
	backend_port := viper.GetString("backend.port")
	backend_full_url := fmt.Sprintf( "%v:%v" , backend_url , backend_port )

	//start the app:
	router.Run(backend_full_url)
}