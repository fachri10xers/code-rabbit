package config

type IsNewUser = bool    // alias
type WebhookTopic string // new type

const (
	WebhookTopicCreatedAuth WebhookTopic = "created-auth"
)
