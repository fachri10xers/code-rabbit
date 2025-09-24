package actions

import (
	"github.com/fachri10xers/code-rabbit/datalayer/models"
	"gorm.io/gorm"
)

type FirebaseAuthActionInterface interface {
	SaveFirebaseAuth(firebaseAuth *models.FirebaseAuth) error
	FetchFirebaseAuthWithUID(uid string) (*models.FirebaseAuth, error)
}

type FirebaseAuthAction struct {
	db *gorm.DB
}

func NewFirebaseAuthAction(db *gorm.DB) FirebaseAuthActionInterface {
	return &FirebaseAuthAction{
		db: db,
	}
}

func (a *FirebaseAuthAction) SaveFirebaseAuth(firebaseAuth *models.FirebaseAuth) error {
	return a.db.Save(&firebaseAuth).Error
}

func (a *FirebaseAuthAction) FetchFirebaseAuthWithUID(uid string) (*models.FirebaseAuth, error) {
	var firebaseAuth models.FirebaseAuth
	err := a.db.Where("firebase_uid = ?", uid).First(&firebaseAuth).Error
	return &firebaseAuth, err
}
