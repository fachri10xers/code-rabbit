package models

import "gorm.io/gorm"

type FirebaseAuth struct {
	gorm.Model
	AuthID      string `gorm:"type:varchar(50);"`
	FirebaseUID string `gorm:"type:varchar(50);"`
	DisplayName string `gorm:"type:varchar(20);"`
	PhoneNumber string `gorm:"type:varchar(20);"`
	PhotoURL    string `gorm:"type:varchar(100);"`
	ProviderID  string `gorm:"type:varchar(100);"`
}
