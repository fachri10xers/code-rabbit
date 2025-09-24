package servicemodel

type FirebaseAuthResponse struct {
	FirebaseUID string `json:"firebase_uid"`
	DisplayName string `json:"display_name"`
	PhoneNumber string `json:"phone_number"`
	PhotoURL    string `json:"photo_url"`
	ProviderID  string `json:"provider_id"`
}
