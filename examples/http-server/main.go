package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	slackverify "github.com/FurkanEmiroglu/slack-verify-go"
)

func main() {
	// Get signing secret from environment variable
	signingSecret := os.Getenv("SLACK_SIGNING_SECRET")
	if signingSecret == "" {
		log.Fatal("SLACK_SIGNING_SECRET environment variable is required")
	}

	http.HandleFunc("/slack/events", handleSlackEvents(signingSecret))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

func handleSlackEvents(signingSecret string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only accept POST requests
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Read the request body
		body, err := io.ReadAll(r.Body)
		if err != nil {
			log.Printf("Error reading request body: %v", err)
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		// Get required headers
		timestamp := r.Header.Get(slackverify.SlackRequestTimestampHeaderVariableName)
		signature := r.Header.Get(slackverify.SlackRequestSignatureHeaderVariableName)

		if timestamp == "" || signature == "" {
			log.Println("Missing required Slack headers")
			http.Error(w, "Missing required headers", http.StatusBadRequest)
			return
		}

		// Prepare verification input
		input := slackverify.VerificationInput{
			Request: slackverify.SlackRequest{
				Timestamp:   timestamp,
				Signature:   signature,
				RequestBody: string(body),
			},
			Credentials: slackverify.SlackCredentials{
				SignSecret: signingSecret,
			},
		}

		// Verify the signature
		verified, err := slackverify.Verify(input)
		if err != nil {
			log.Printf("Verification error: %v", err)
			http.Error(w, fmt.Sprintf("Verification error: %v", err), http.StatusUnauthorized)
			return
		}

		if !verified {
			log.Println("Invalid signature")
			http.Error(w, "Invalid signature", http.StatusUnauthorized)
			return
		}

		// Request is verified - process it
		log.Println("Request verified successfully")
		log.Printf("Request body: %s", string(body))

		// Respond to Slack
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}
}
