package models

import "gorm.io/gorm"

type EmailAuth struct {
	gorm.Model
	AuthID          string `gorm:"type:varchar(50);"`
	Username        string `gorm:"type:varchar(50);"`
	Password        string `gorm:"type:varchar(100);"`
	IsEmailVerified bool   `gorm:"type:boolean;"`
}
