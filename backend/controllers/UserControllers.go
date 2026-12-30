package controllers

import (
	"realTimeVideo/backend/models"
	"realTimeVideo/backend/initializers"
	"net/http"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"os"
	"time"
	"realTimeVideo/backend/dto"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/viper"
)

func SignUpUser(ctx *gin.Context) {

	var userDetails models.Users

	err := ctx.Bind(&userDetails)
	if err != nil { //couldnt bind into userDetails
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "user details unaccesptable"})
		return
	}

	found := initializers.DBptr.First(&userDetails, "user_name = ?", userDetails.UserName)
	if found == nil{
		ctx.JSON(http.StatusConflict, gin.H{"error": "username already exists"})
		return
	}

	//bcrypt will hash the users passwords in the db: will generate a 22dig salt, and encrypt the password to a combined string of the both: (salt+hash)
	hash, err := bcrypt.GenerateFromPassword([]byte(userDetails.Password), 10) //10(cost)- how slow the hashing alg will be
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "failed to hash the password"})
		return
	}

	newUser := models.Users{
		UserName: userDetails.UserName,
		Password: string(hash),
		Permissions: false,
	}

	result := initializers.DBptr.Create(&newUser)

	if result.Error != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "failed to register new user"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"messge": "new user registerd and saved in tha database"})
}


func SignInUser(ctx *gin.Context) {

	var login_input dto.LoginRequest

	err := ctx.Bind(&login_input) //will take the json from the front, and convert it to login_input type
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "input not valid, please try again"})
		return
	}

	var login_user models.Users

	//select * from users where user_name = login_input.user_name , First - will stop searching when found 1
	found := initializers.DBptr.First(&login_user, "user_name = ?", login_input.UserName)
	if found.Error != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "user name is not registered"})
		return
	}

	//will hash the inputed password with his salt, and compare to the same user's password from the DB:
	err = bcrypt.CompareHashAndPassword([]byte(login_user.Password), []byte(login_input.Password))
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "password incorrect"})
		return
	}

	//login info valid - will genarate a token with the userID and exp:
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"subject": login_user.UserID,
		"exp":     time.Now().Add(time.Minute * 30).Unix(),
	})
	secret := os.Getenv("secret")

	// Sign in and get the complete encoded token as a string using the secret signature
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "failed to create token"})
		return
	}

	//packs the token into a cookie - which the browser will attach to every request
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie( viper.GetString("token_name") , tokenString , viper.GetInt("token_max_age") , "/", "", false, true) //30 minutes, httponly - onlye the browser and the server can read

	var userResponse = dto.LoginResponse{
		UserName: login_user.UserName ,
		Permissions: login_user.Permissions, }

	//sends the cookie to the front, so the front can read it and store the user name and permissions
	ctx.JSON(http.StatusOK, gin.H{ "user": userResponse })
}

func LogoutUser(ctx *gin.Context) {

	// 		cookie: ( name , value , maxAge , path , domain , secure , http-only )
	ctx.SetCookie( "Authorization" , "" , -1 , "/" , "localhost" , false , true)//the cookie has max age of -1 so the browser will automaticly delete it.
	ctx.JSON(http.StatusOK, gin.H{"msg":"user logged out and cookie deleted"} )

}

//validate the user is who he is:
func ValidateUser(ctx *gin.Context) {
	
	// get the userData from the local memmory of the router
	userData, exists := ctx.Get("user")
	if exists != true {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "user dosn't have authintication"})
		return
	}

	//from gin user type to DB user type:
	user := userData.(models.Users)

	ctx.JSON(http.StatusOK, gin.H{
		"UserName":    user.UserName,
		"Permissions": user.Permissions,
	})
}
