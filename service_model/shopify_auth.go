package servicemodel

type ShopifyAuthResponse struct {
	AccessToken                     string  `json:"access_token"`
	ShopifyID                       int64   `json:"shopify_id"`
	Name                            string  `json:"name"`
	ShopOwner                       string  `json:"shop_owner"`
	CustomerEmail                   string  `json:"customer_email"`
	Address1                        string  `json:"address1"`
	Address2                        string  `json:"address2"`
	City                            string  `json:"city"`
	Country                         string  `json:"country"`
	CountryCode                     string  `json:"country_code"`
	CountryName                     string  `json:"country_name"`
	Currency                        string  `json:"currency"`
	Domain                          string  `json:"domain"`
	Latitude                        float64 `json:"latitude"`
	Longitude                       float64 `json:"longitude"`
	Phone                           string  `json:"phone"`
	Province                        string  `json:"province"`
	ProvinceCode                    string  `json:"province_code"`
	Zip                             string  `json:"zip"`
	MoneyFormat                     string  `json:"money_format"`
	MoneyWithCurrencyFormat         string  `json:"money_with_currency_format"`
	WeightUnit                      string  `json:"weight_unit"`
	MyShopifyDomain                 string  `json:"my_shopify_domain"`
	PlanName                        string  `json:"plan_name"`
	PlanDisplayName                 string  `json:"plan_display_name"`
	PasswordEnabled                 bool    `json:"password_enabled"`
	PrimaryLocale                   string  `json:"primary_locale"`
	PrimaryLocationId               int64   `json:"primary_location_id"`
	Timezone                        string  `json:"timezone"`
	IanaTimezone                    string  `json:"iana_timezone"`
	ForceSSL                        bool    `json:"force_ssl"`
	TaxShipping                     bool    `json:"tax_shipping"`
	TaxesIncluded                   bool    `json:"taxes_included"`
	HasStorefront                   bool    `json:"has_storefront"`
	HasDiscounts                    bool    `json:"has_discounts"`
	HasGiftcards                    bool    `json:"has_giftcards"`
	SetupRequire                    bool    `json:"setup_require"`
	CountyTaxes                     bool    `json:"county_taxes"`
	CheckoutAPISupported            bool    `json:"checkout_api_supported"`
	Source                          string  `json:"source"`
	GoogleAppsDomain                string  `json:"google_apps_domain"`
	GoogleAppsLoginEnabled          bool    `json:"google_apps_login_enabled"`
	MoneyInEmailsFormat             string  `json:"money_in_emails_format"`
	MoneyWithCurrencyInEmailsFormat string  `json:"money_with_currency_in_emails_format"`
	EligibleForPayments             bool    `json:"eligible_for_payments"`
	RequiresExtraPaymentsAgreement  bool    `json:"requires_extra_payments_agreement"`
	PreLaunchEnabled                bool    `json:"pre_launch_enabled"`
}

type ShopifyAuthorizedURLResponse struct {
	AuthorizedURL string `json:"authorized_url"`
	IsAuthorized  bool   `json:"is_authorized"`
}
