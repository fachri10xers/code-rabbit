package actions

import (
	"strings"

	"github.com/fachri10xers/code-rabbit/datalayer/models"
	"gorm.io/gorm"
)

type AuthActionInterface interface {
	SaveAuth(auth *models.Auth) error
	FetchAuthByEmail(email string) (*models.Auth, error)
	FetchAuthByUID(uid string) (*models.Auth, error)
	FetchAuthByUsername(username string) (*models.Auth, error)
	SoftDeleteAuth(auth *models.Auth) error
	UpdateAuth(auth *models.Auth) error
}

type AuthAction struct {
	db *gorm.DB
}

func NewAuthAction(db *gorm.DB) AuthActionInterface {
	return &AuthAction{
		db: db,
	}
}

func (a *AuthAction) SaveAuth(auth *models.Auth) error {
	return a.db.Save(&auth).Error
}

func (a *AuthAction) UpdateAuth(auth *models.Auth) error {
	// for update associations’s data, see https://gorm.io/docs/associations.html
	return a.db.Session(&gorm.Session{FullSaveAssociations: true}).Updates(&auth).Error
}

func (a *AuthAction) FetchAuthByEmail(email string) (*models.Auth, error) {
	var auth models.Auth
	err := a.db.Where("LOWER(email) = ?", strings.ToLower(email)).
		Preload("EmailAuth").
		Preload("FirebaseAuth").
		Preload("ShopifyAuth").
		First(&auth).
		Error

	if err != nil {
		return nil, err
	}

	return &auth, nil
}

func (a *AuthAction) FetchAuthByUID(uid string) (*models.Auth, error) {
	var auth models.Auth
	err := a.db.Where("uid = ?", uid).
		Preload("EmailAuth").
		Preload("FirebaseAuth").
		Preload("ShopifyAuth").
		First(&auth).
		Error
	return &auth, err
}

func (a *AuthAction) FetchAuthByUsername(username string) (*models.Auth, error) {
	var auth models.Auth
	err := a.db.Joins("JOIN email_auths ea on ea.auth_id = auths.uid").
		Where("LOWER(ea.username) = ?", strings.ToLower(username)).
		Preload("EmailAuth").
		Preload("FirebaseAuth").
		Preload("ShopifyAuth").
		First(&auth).
		Error

	if err != nil {
		return nil, err
	}

	return &auth, nil
}

func (a *AuthAction) SoftDeleteAuth(auth *models.Auth) error {
	return a.db.Select("EmailAuth", "FirebaseAuth", "ShopifyAuth").Delete(&auth).Error
}
