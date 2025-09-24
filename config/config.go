package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/spf13/viper"
)

var c Config

const DateTimeFormat = "2006-01-02T15:04:05.999999"

type Config struct {
	DB             DatabaseConfig `mapstructure:"db"`
	Platform       PlatformConfig `mapstructure:"platform"`
	Auth           AuthConfig     `mapstructure:"auth"`
	Postmark       PostmarkConfig `mapstructure:"postmark"`
	OTPConfig      OTPConfig      `mapstructure:"otp_config"`
	ShopifyConfig  ShopifyConfig  `mapstructure:"shopify_config"`
	FirebaseConfig FirebaseConfig `mapstructure:"firebase_config"`
	Webhooks       Webhooks       `mapstructure:"webhooks"`
}

type DatabaseConfig struct {
	Host                string `mapstructure:"host"`
	Port                int    `mapstructure:"port"`
	User                string `mapstructure:"user"`
	Password            string `mapstructure:"password"`
	Schema              string `mapstructure:"schema"`
	MigrateSchema       bool   `mapstructure:"migrate_schema"`
	MigrateData         bool   `mapstructure:"migrate_data"`
	MaxIdealConnections int    `mapstructure:"max_ideal_connections"`
	Debug               bool   `mapstructure:"debug"`
}

type PlatformConfig struct {
	BaseURL string `mapstructure:"base_url"`
	Env     string `mapstructure:"env"`
	Port    string `mapstructure:"port"`
	Version string `mapstructure:"version"`
}

type AuthConfig struct {
	SecretKey               string        `mapstructure:"secret_key"`   // a 16-32 character random string for auth
	TokenExpiry             time.Duration `mapstructure:"token_expiry"` // how long the auth token should be valid in days
	AuthLink                string        `mapstructure:"auth_link"`
	GeneratedPasswordLength int           `mapstructure:"generated_password_length"`
}

type PostmarkConfig struct {
	ServerToken   string           `mapstructure:"server_token"`
	AccountToken  string           `mapstructure:"account_token"`
	AdminEmail    string           `mapstructure:"admin_email"`
	AdminName     string           `mapstructure:"admin_name"`
	TemplateIdMap map[string]int64 `mapstructure:"template_id_map"`
}

type OTPConfig struct {
	MaxCharacters int `mapstructure:"max_characters"`
	RateLimit     int `mapstructure:"rate_limit"`
}

type ShopifyConfig struct {
	AuthCallbackURL string               `mapstructure:"auth_callback_url"`
	Scope           string               `mapstructure:"scope"`
	Credentials     []ShopifyCredentials `mapstructure:"credentials"`
}

type ShopifyCredentials struct {
	ApiKey    string `mapstructure:"api_key"`
	ApiSecret string `mapstructure:"api_secret"`
}

type FirebaseConfig struct {
	CredentialPath string `mapstructure:"credential_path"`
}

type Webhooks struct {
	CreatedAuth string `mapstructure:"created_auth"`
}

const Delimiter = "::"
const OtpChars = "1234567890"

func Load(path string) {
	configName := os.Getenv("CONFIG")
	if configName == "" {
		configName = "config"
	}
	viper.SetConfigName(configName) // name of config file (without extension)
	viper.SetConfigType("yaml")     // REQUIRED if the config file does not have the extension in the name
	viper.AddConfigPath(path)       // path to look for the config file in

	err := viper.ReadInConfig() // Find and read the config file
	if err != nil {             // Handle errors reading the config file
		panic(fmt.Errorf("fatal error config file: %s", err))
	}

	err = viper.Unmarshal(&c)
	if err != nil {
		log.Fatalf("can not load config: %s", err)
	}
}

func Get() Config {
	return c
}
