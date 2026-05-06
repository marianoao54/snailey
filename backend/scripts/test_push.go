package main

import (
	"context"
	"log"
	"os"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
)

func main() {
	fcmCredsPath := os.Getenv("FCM_CREDENTIALS_JSON_PATH")
	if fcmCredsPath == "" {
		fcmCredsPath = "../fcm-credentials.json"
	}

	var opts []option.ClientOption
	if fcmCredsPath != "" {
		if _, err := os.Stat(fcmCredsPath); err == nil {
			opts = append(opts, option.WithCredentialsFile(fcmCredsPath))
			log.Printf("Using FCM credentials file: %s", fcmCredsPath)
		} else {
			log.Println("Credentials file not found, trying Application Default Credentials...")
		}
	}

	app, err := firebase.NewApp(context.Background(), nil, opts...)
	if err != nil {
		log.Fatalf("Failed to initialize Firebase App: %v", err)
	}

	client, err := app.Messaging(context.Background())
	if err != nil {
		log.Fatalf("Failed to initialize Firebase Messaging: %v", err)
	}

	testToken := os.Getenv("FCM_TEST_TOKEN")
	if testToken == "" {
		log.Fatal("Please provide FCM_TEST_TOKEN environment variable to test push notifications.")
	}

	message := &messaging.Message{
		Token: testToken,
		Notification: &messaging.Notification{
			Title: "Test Notification",
			Body:  "This is a test notification from Snailey Walker MVP verification.",
		},
	}

	response, err := client.Send(context.Background(), message)
	if err != nil {
		log.Fatalf("Failed to send notification: %v", err)
	}

	log.Printf("Successfully sent E2E test message: %s", response)
}
