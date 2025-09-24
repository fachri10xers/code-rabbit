package email_service

import "github.com/keighl/postmark"

func NewPostmarkClient(serverToken string, accountToken string) *postmark.Client {
	return postmark.NewClient(serverToken, accountToken)
}
