package dto

type LoginRequest struct {
	UserName string `json:"UserName"`
	Password string `json:"Password"`
}

type LoginResponse struct {

	UserName 	string 	`json:"UserName"`
	Permissions bool 	`json:"Permissions"`
}

type SignupRequest struct {
 	UserName string `json:"UserName"`
 	Email    string `json:"Email"`
 	Password string `json:"Password"`
}

type SignupResponse struct{
	UserName 	string `json:"UserName"`
	Permissions bool   `json:"Permissions"`
}