package models

import (
	"github.com/fachri10xers/code-rabbit/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OTP struct {
	gorm.Model
	ExternalID string `gorm:"type:varchar(50);uniqueIndex;"`
	Email      string `gorm:"type:varchar(50);"`
	Code       string `gorm:"type:varchar(6);"`
	IsUsed     bool   `gorm:"type:boolean;default:false"`
}

func (o *OTP) BeforeCreate(*gorm.DB) error {
	if utils.IsEmptyString(o.ExternalID) {
		o.ExternalID = uuid.New().String()
	}

	return nil
}
