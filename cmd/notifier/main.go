package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-aws/sqs"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/mohamadmahdizr/RestAPIProject/internal/config"
	"github.com/mohamadmahdizr/RestAPIProject/internal/models"
	"github.com/mohamadmahdizr/RestAPIProject/internal/notifications"
	"github.com/mohamadmahdizr/RestAPIProject/internal/providers"
)

func main() {
	log.Println("Starting notifier service...")

	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	emailConfig := notifications.SMTPConfig{
		Host:     cfg.SMTP.Host,
		Port:     cfg.SMTP.Port,
		Username: cfg.SMTP.Username,
		Password: cfg.SMTP.Password,
		From:     cfg.SMTP.From,
	}

	emailNotifier := notifications.NewEmailNotifier(&emailConfig)

	awsCfg, err := providers.CreateAWSConfig(ctx, cfg.AWS.S3Endpoint, cfg.AWS.Region)

	if err != nil {
		log.Fatal("Failed to create AWS config: ", err)
	}

	logger := watermill.NewStdLogger(false, false)

	sqsSubscriber, err := sqs.NewSubscriber(sqs.SubscriberConfig{
		AWSConfig: awsCfg,
	}, logger)

	if err != nil {
		log.Fatal("Failed to create SQS subscriber: ", err)
	}

	messages, err := sqsSubscriber.Subscribe(ctx, cfg.AWS.EventQueueName)

	if err != nil {
		_ = sqsSubscriber.Close()
		log.Fatal("Failed to subscribe to SQS queue: ", err)
	}
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	log.Println("Notifier service is running. Waiting for messages...")
	for {
		select {
		case msg := <-messages:
			if err := processMessage(msg, emailNotifier); err != nil {
				log.Printf("Failed to process message: %v", err)
				msg.Nack()
			} else {
				msg.Ack()
			}
		case sig := <-sigChan:
			log.Printf("Received signal: %v. Shutting down...", sig)
			_ = sqsSubscriber.Close()
			return
		}
	}
}
func processMessage(msg *message.Message, emailNotifier *notifications.EmailNotifier) error {
	eventType := msg.Metadata.Get("event_type")
	switch eventType {
	case "user_logged_in":
		return handleUserLoggedIn(msg, emailNotifier)
	default:
		log.Printf("Unknown event type: %s", eventType)
		return nil
	}
}
func handleUserLoggedIn(msg *message.Message, emailNotifier *notifications.EmailNotifier) error {
	var user models.User
	err := json.Unmarshal(msg.Payload, &user)
	if err != nil {
		return err
	}
	username := user.FirstName + " " + user.LastName
	if username == " " {
		username = "User"
	}
	log.Printf("User logged in: %s", username)
	return emailNotifier.SendLoginNotification(user.Email, username)
}
