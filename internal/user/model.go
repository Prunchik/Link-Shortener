package user

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name     string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email" gorm:"index"`
}
