package actions

import (
	"strings"
	"time"

	"github.com/fachri10xers/code-rabbit/datalayer/models"
	"gorm.io/gorm"
)

type OTPActionInterface interface {
	SaveOTP(otp *models.OTP) error
	FetchOTPByCode(code string) (*models.OTP, error)
	MarkAllIsUsed(email string) error
	IsRateLimit(email string, after time.Time) (bool, error)
}

type OTPAction struct {
	db *gorm.DB
}

func NewOTPAction(db *gorm.DB) OTPActionInterface {
	return &OTPAction{
		db: db,
	}
}

func (oa *OTPAction) SaveOTP(otp *models.OTP) error {
	return oa.db.Save(&otp).Error
}

func (oa *OTPAction) FetchOTPByCode(code string) (*models.OTP, error) {
	var otp models.OTP
	err := oa.db.Where("code = ?", code).First(&otp).Error
	return &otp, err
}

func (oa *OTPAction) MarkAllIsUsed(email string) error {
	return oa.db.Model(&models.OTP{}).Where("LOWER(email) = ?", strings.ToLower(email)).Update("is_used", true).Error
}

func (oa *OTPAction) IsRateLimit(email string, after time.Time) (bool, error) {
	var total int64
	err := oa.db.Model(&models.OTP{}).
		Where("LOWER(email) = ?", strings.ToLower(email)).Where("created_at > ?", after).Count(&total).Error
	return total > 0, err
}
