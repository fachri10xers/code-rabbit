package models

import (
	"github.com/fachri10xers/code-rabbit/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Auth struct {
	gorm.Model
	UID          string        `gorm:"type:varchar(50);uniqueIndex;"`
	Email        string        `gorm:"type:varchar(50);"`
	EmailAuth    *EmailAuth    `gorm:"foreignKey:AuthID;references:UID"`
	FirebaseAuth *FirebaseAuth `gorm:"foreignKey:AuthID;references:UID"`
	ShopifyAuth  *ShopifyAuth  `gorm:"foreignKey:AuthID;references:UID"`
}

func (a *Auth) BeforeCreate(*gorm.DB) error {
	if utils.IsEmptyString(a.UID) {
		a.UID = uuid.New().String()
	}

	return nil
}
