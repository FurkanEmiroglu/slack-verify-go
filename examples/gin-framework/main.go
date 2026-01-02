package main

import (
	"io"
	"log"
	"os"

	slackverify "github.com/FurkanEmiroglu/slack-verify-go"
	"github.com/gin-gonic/gin"
)

func main() {
	// Get signing secret from environment variable
	signingSecret := os.Getenv("SLACK_SIGNING_SECRET")
	if signingSecret == "" {
		log.Fatal("SLACK_SIGNING_SECRET environment variable is required")
	}

	r := gin.Default()

	// Middleware for Slack signature verification
	r.Use(slackVerificationMiddleware(signingSecret))

	// Slack events endpoint
	r.POST("/slack/events", handleSlackEvents)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

// slackVerificationMiddleware creates a Gin middleware that verifies Slack request signatures
func slackVerificationMiddleware(signingSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only verify POST requests to /slack/* paths
		if c.Request.Method != "POST" || c.Request.URL.Path[:7] != "/slack/" {
			c.Next()
			return
		}

		// Read the request body
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(400, gin.H{"error": "Bad request"})
			c.Abort()
			return
		}

		// Get required headers
		timestamp := c.GetHeader(slackverify.SlackRequestTimestampHeaderVariableName)
		signature := c.GetHeader(slackverify.SlackRequestSignatureHeaderVariableName)

		if timestamp == "" || signature == "" {
			c.JSON(400, gin.H{"error": "Missing required headers"})
			c.Abort()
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
			c.JSON(401, gin.H{"error": "Verification failed"})
			c.Abort()
			return
		}

		if !verified {
			log.Println("Invalid signature")
			c.JSON(401, gin.H{"error": "Invalid signature"})
			c.Abort()
			return
		}

		// Store the body in context for the handler to use
		c.Set("slack_body", string(body))

		c.Next()
	}
}

func handleSlackEvents(c *gin.Context) {
	// Get the verified request body from context
	body, exists := c.Get("slack_body")
	if !exists {
		c.JSON(500, gin.H{"error": "Internal server error"})
		return
	}

	log.Println("Request verified successfully")
	log.Printf("Request body: %s", body)

	// Process the Slack event here
	c.JSON(200, gin.H{"status": "ok"})
}
