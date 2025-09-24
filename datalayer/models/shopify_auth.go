package models

import (
	"gorm.io/gorm"
)

type ShopifyAuth struct {
	gorm.Model
	AuthID                          string  `gorm:"type:varchar(50);"`
	AccessToken                     string  `gorm:"type:varchar(50);"`
	ShopifyID                       int64   `gorm:"type:bigint;"`
	Name                            string  `gorm:"type:varchar(50);"`
	ShopOwner                       string  `gorm:"type:varchar(50);"`
	CustomerEmail                   string  `gorm:"type:varchar(50);"`
	Address1                        string  `gorm:"type:text;"`
	Address2                        string  `gorm:"type:text;"`
	City                            string  `gorm:"type:varchar(50);"`
	Country                         string  `gorm:"type:varchar(50);"`
	CountryCode                     string  `gorm:"type:varchar(20);"`
	CountryName                     string  `gorm:"type:varchar(50);"`
	Currency                        string  `gorm:"type:varchar(50);"`
	Domain                          string  `gorm:"type:varchar(50);"`
	Latitude                        float64 `gorm:"type:bigint;"`
	Longitude                       float64 `gorm:"type:bigint;"`
	Phone                           string  `gorm:"type:varchar(20);"`
	Province                        string  `gorm:"type:varchar(50);"`
	ProvinceCode                    string  `gorm:"type:varchar(20);"`
	Zip                             string  `gorm:"type:varchar(20);"`
	MoneyFormat                     string  `gorm:"type:varchar(20);"`
	MoneyWithCurrencyFormat         string  `gorm:"type:varchar(20);"`
	WeightUnit                      string  `gorm:"type:varchar(20);"`
	MyShopifyDomain                 string  `gorm:"type:varchar(50);"`
	PlanName                        string  `gorm:"type:varchar(20);"`
	PlanDisplayName                 string  `gorm:"type:varchar(20);"`
	PasswordEnabled                 bool    `gorm:"type:boolean;"`
	PrimaryLocale                   string  `gorm:"type:varchar(10);"`
	PrimaryLocationId               int64   `gorm:"type:bigint;"`
	Timezone                        string  `gorm:"type:varchar(20);"`
	IanaTimezone                    string  `gorm:"type:varchar(20);"`
	ForceSSL                        bool    `gorm:"type:boolean;"`
	TaxShipping                     bool    `gorm:"type:boolean;"`
	TaxesIncluded                   bool    `gorm:"type:boolean;"`
	HasStorefront                   bool    `gorm:"type:boolean;"`
	HasDiscounts                    bool    `gorm:"type:boolean;"`
	HasGiftcards                    bool    `gorm:"type:boolean;"`
	SetupRequire                    bool    `gorm:"type:boolean;"`
	CountyTaxes                     bool    `gorm:"type:boolean;"`
	CheckoutAPISupported            bool    `gorm:"type:boolean;"`
	Source                          string  `gorm:"type:varchar(50);"`
	GoogleAppsDomain                string  `gorm:"type:varchar(50);"`
	GoogleAppsLoginEnabled          bool    `gorm:"type:boolean;"`
	MoneyInEmailsFormat             string  `gorm:"type:varchar(20);"`
	MoneyWithCurrencyInEmailsFormat string  `gorm:"type:varchar(20);"`
	EligibleForPayments             bool    `gorm:"type:boolean;"`
	RequiresExtraPaymentsAgreement  bool    `gorm:"type:boolean;"`
	PreLaunchEnabled                bool    `gorm:"type:boolean;"`
}
