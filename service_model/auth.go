package servicemodel

import "time"

type AuthResponse struct {
	AuthToken string    `json:"auth_token"`
	Expiry    time.Time `json:"expiry"`
}

type AuthDetailResponse struct {
	UID                  string                `json:"uid"`
	Email                string                `json:"email"`
	EmailAuthResponse    *EmailAuthResponse    `json:"email_auth"`
	FirebaseAuthResponse *FirebaseAuthResponse `json:"firebase_auth"`
	ShopifyAuthResponse  *ShopifyAuthResponse  `json:"shopify_auth"`
}

type DeleteMemberRequest struct {
	Email string `json:"email"`
}

type UpdateAuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
