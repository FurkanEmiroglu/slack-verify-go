// Package slackverify provides utilities for verifying Slack request signatures.
//
// This package implements the Slack request signature verification process
// as described in the Slack API documentation. It helps ensure that requests
// to your application are genuinely from Slack.
package slackverify

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"
)

const (
	// SlackRequestTimestampHeaderVariableName is the HTTP header name for the request timestamp
	SlackRequestTimestampHeaderVariableName = "X-Slack-Request-Timestamp"

	// SlackRequestSignatureHeaderVariableName is the HTTP header name for the request signature
	SlackRequestSignatureHeaderVariableName = "X-Slack-Signature"

	// DefaultTimestampTolerance is the default maximum age for a request (5 minutes)
	DefaultTimestampTolerance = 5 * time.Minute
)

// SlackRequest contains the essential components of a Slack HTTP request
// needed for signature verification.
type SlackRequest struct {
	// Timestamp from the X-Slack-Request-Timestamp header
	Timestamp string

	// Signature from the X-Slack-Signature header
	Signature string

	// RequestBody is the raw request body as received
	RequestBody string
}

// SlackCredentials contains the Slack signing secret used for verification.
type SlackCredentials struct {
	// SignSecret is your Slack app's signing secret
	SignSecret string
}

// VerificationInput wraps the request and credentials needed for verification.
type VerificationInput struct {
	Request     SlackRequest
	Credentials SlackCredentials
}

// IsSignatureVerified verifies that a Slack request signature is valid.
//
// It performs the following checks:
//  1. Validates that the timestamp is a valid integer
//  2. Ensures the request is not older than 5 minutes (replay attack protection)
//  3. Computes the expected signature using HMAC SHA256
//  4. Compares the computed signature with the provided signature
//
// Returns a pointer to a boolean (true if verified, false otherwise) and an error.
// The boolean is returned as a pointer for backwards compatibility.
func IsSignatureVerified(input VerificationInput) (*bool, error) {
	return IsSignatureVerifiedWithTolerance(input, DefaultTimestampTolerance)
}

// IsSignatureVerifiedWithTolerance verifies a Slack request signature with a custom timestamp tolerance.
//
// This function is useful when you need to adjust the acceptable time window for requests.
func IsSignatureVerifiedWithTolerance(input VerificationInput, tolerance time.Duration) (*bool, error) {
	result := false

	// Parse the timestamp
	tsInt, err := strconv.ParseInt(input.Request.Timestamp, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("couldn't parse slack timestamp: %w", err)
	}

	// Check if the request is too old (replay attack protection)
	if time.Since(time.Unix(tsInt, 0)) > tolerance {
		return &result, fmt.Errorf("timestamp too old")
	}

	// Compute the expected signature
	baseString := fmt.Sprintf("v0:%s:%s", input.Request.Timestamp, input.Request.RequestBody)
	mac := hmac.New(sha256.New, []byte(input.Credentials.SignSecret))
	mac.Write([]byte(baseString))
	expectedSignature := "v0=" + hex.EncodeToString(mac.Sum(nil))

	// Compare signatures using constant-time comparison
	result = hmac.Equal([]byte(expectedSignature), []byte(input.Request.Signature))
	return &result, nil
}

// Verify is a convenience function that returns a simple bool and error.
//
// Unlike IsSignatureVerified, this function returns a bool directly rather than a pointer.
// Returns true if the signature is valid, false otherwise.
func Verify(input VerificationInput) (bool, error) {
	result, err := IsSignatureVerified(input)
	if err != nil {
		return false, err
	}
	if result == nil {
		return false, nil
	}
	return *result, nil
}
