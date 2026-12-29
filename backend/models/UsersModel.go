package models

import (
	"time"
)

type UsersModel struct {
	UserID      		uint   	`gorm:"primaryKey;column:user_id;autoIncrement"`
	UserName    		string 	`gorm:"column:user_name" json:"UserName"` 
	Password    		string 	`gorm:"column:password" json:"Password"`
	Permissions 		bool   	`gorm:"column:permissions" json:"Permissions"`
	ClassificationLevel uint 	`gorm:"column:classification_level" json:"ClassificationLevel"`
	CreatedAt time.Time      	`json:"-"`
	UpdatedAt time.Time      	`json:"-"`
}