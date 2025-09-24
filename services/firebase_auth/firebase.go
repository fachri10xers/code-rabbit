package firebase_auth_service

import (
	"context"
	"fmt"
	"os"

	firebase "firebase.google.com/go"
	"firebase.google.com/go/auth"
	"github.com/fachri10xers/code-rabbit/utils"
	"github.com/sirupsen/logrus"
)

func NewFirebaseClient(credPath string) *auth.Client {
	ctx := context.Background()
	if os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") == "" {
		err := os.Setenv("GOOGLE_APPLICATION_CREDENTIALS", credPath)
		if err != nil {
			fmt.Println(err)
		}
	}

	if utils.IsEmptyString(credPath) {
		logrus.Errorf("NewFirebaseClient: error firebase cred path is empty")
		return nil
	}

	app, err := firebase.NewApp(ctx, nil)
	if err != nil {
		logrus.Fatalf("NewFirebaseClient: error initializing firebase service: %v\n", err)
	}
	// Get an auth client from the firebase.App
	client, err := app.Auth(ctx)
	if err != nil {
		logrus.Fatalf("error getting Firebase Auth client: %v\n", err)
	}

	return client
}
