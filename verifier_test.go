package slackverify

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"testing"
	"time"
)

func TestIsSignatureVerified(t *testing.T) {
	signingSecret := "8f742231b10e8888abcd99yyyzzz85a5"
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	requestBody := `{"type":"url_verification","challenge":"test_challenge"}`

	// Generate valid signature
	baseString := fmt.Sprintf("v0:%s:%s", timestamp, requestBody)
	mac := hmac.New(sha256.New, []byte(signingSecret))
	mac.Write([]byte(baseString))
	validSignature := "v0=" + hex.EncodeToString(mac.Sum(nil))

	tests := []struct {
		name       string
		input      VerificationInput
		wantResult bool
		wantError  bool
		errorMsg   string
	}{
		{
			name: "valid signature",
			input: VerificationInput{
				Request: SlackRequest{
					Timestamp:   timestamp,
					Signature:   validSignature,
					RequestBody: requestBody,
				},
				Credentials: SlackCredentials{
					SignSecret: signingSecret,
				},
			},
			wantResult: true,
			wantError:  false,
		},
		{
			name: "invalid signature",
			input: VerificationInput{
				Request: SlackRequest{
					Timestamp:   timestamp,
					Signature:   "v0=invalid_signature",
					RequestBody: requestBody,
				},
				Credentials: SlackCredentials{
					SignSecret: signingSecret,
				},
			},
			wantResult: false,
			wantError:  false,
		},
		{
			name: "wrong signing secret",
			input: VerificationInput{
				Request: SlackRequest{
					Timestamp:   timestamp,
					Signature:   validSignature,
					RequestBody: requestBody,
				},
				Credentials: SlackCredentials{
					SignSecret: "wrong_secret",
				},
			},
			wantResult: false,
			wantError:  false,
		},
		{
			name: "invalid timestamp format",
			input: VerificationInput{
				Request: SlackRequest{
					Timestamp:   "invalid",
					Signature:   validSignature,
					RequestBody: requestBody,
				},
				Credentials: SlackCredentials{
					SignSecret: signingSecret,
				},
			},
			wantResult: false,
			wantError:  true,
			errorMsg:   "couldn't parse slack timestamp",
		},
		{
			name: "timestamp too old",
			input: VerificationInput{
				Request: SlackRequest{
					Timestamp:   strconv.FormatInt(time.Now().Add(-10*time.Minute).Unix(), 10),
					Signature:   validSignature,
					RequestBody: requestBody,
				},
				Credentials: SlackCredentials{
					SignSecret: signingSecret,
				},
			},
			wantResult: false,
			wantError:  true,
			errorMsg:   "timestamp too old",
		},
		{
			name: "tampered request body",
			input: VerificationInput{
				Request: SlackRequest{
					Timestamp:   timestamp,
					Signature:   validSignature,
					RequestBody: `{"type":"url_verification","challenge":"tampered"}`,
				},
				Credentials: SlackCredentials{
					SignSecret: signingSecret,
				},
			},
			wantResult: false,
			wantError:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := IsSignatureVerified(tt.input)

			if tt.wantError {
				if err == nil {
					t.Errorf("IsSignatureVerified() expected error, got nil")
					return
				}
				if tt.errorMsg != "" && err.Error()[:len(tt.errorMsg)] != tt.errorMsg {
					t.Errorf("IsSignatureVerified() error = %v, want error containing %v", err, tt.errorMsg)
				}
				return
			}

			if err != nil {
				t.Errorf("IsSignatureVerified() unexpected error = %v", err)
				return
			}

			if result == nil {
				t.Errorf("IsSignatureVerified() returned nil result")
				return
			}

			if *result != tt.wantResult {
				t.Errorf("IsSignatureVerified() = %v, want %v", *result, tt.wantResult)
			}
		})
	}
}

func TestVerify(t *testing.T) {
	signingSecret := "8f742231b10e8888abcd99yyyzzz85a5"
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	requestBody := `{"type":"url_verification","challenge":"test_challenge"}`

	// Generate valid signature
	baseString := fmt.Sprintf("v0:%s:%s", timestamp, requestBody)
	mac := hmac.New(sha256.New, []byte(signingSecret))
	mac.Write([]byte(baseString))
	validSignature := "v0=" + hex.EncodeToString(mac.Sum(nil))

	tests := []struct {
		name       string
		input      VerificationInput
		wantResult bool
		wantError  bool
	}{
		{
			name: "valid signature",
			input: VerificationInput{
				Request: SlackRequest{
					Timestamp:   timestamp,
					Signature:   validSignature,
					RequestBody: requestBody,
				},
				Credentials: SlackCredentials{
					SignSecret: signingSecret,
				},
			},
			wantResult: true,
			wantError:  false,
		},
		{
			name: "invalid signature",
			input: VerificationInput{
				Request: SlackRequest{
					Timestamp:   timestamp,
					Signature:   "v0=invalid",
					RequestBody: requestBody,
				},
				Credentials: SlackCredentials{
					SignSecret: signingSecret,
				},
			},
			wantResult: false,
			wantError:  false,
		},
		{
			name: "error case",
			input: VerificationInput{
				Request: SlackRequest{
					Timestamp:   "invalid",
					Signature:   validSignature,
					RequestBody: requestBody,
				},
				Credentials: SlackCredentials{
					SignSecret: signingSecret,
				},
			},
			wantResult: false,
			wantError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Verify(tt.input)

			if tt.wantError {
				if err == nil {
					t.Errorf("Verify() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("Verify() unexpected error = %v", err)
				return
			}

			if result != tt.wantResult {
				t.Errorf("Verify() = %v, want %v", result, tt.wantResult)
			}
		})
	}
}

func TestIsSignatureVerifiedWithTolerance(t *testing.T) {
	signingSecret := "8f742231b10e8888abcd99yyyzzz85a5"
	requestBody := `{"type":"url_verification","challenge":"test_challenge"}`

	// Create a timestamp 7 minutes old
	oldTimestamp := strconv.FormatInt(time.Now().Add(-7*time.Minute).Unix(), 10)
	baseString := fmt.Sprintf("v0:%s:%s", oldTimestamp, requestBody)
	mac := hmac.New(sha256.New, []byte(signingSecret))
	mac.Write([]byte(baseString))
	signature := "v0=" + hex.EncodeToString(mac.Sum(nil))

	input := VerificationInput{
		Request: SlackRequest{
			Timestamp:   oldTimestamp,
			Signature:   signature,
			RequestBody: requestBody,
		},
		Credentials: SlackCredentials{
			SignSecret: signingSecret,
		},
	}

	// Should fail with default tolerance (5 minutes)
	result, err := IsSignatureVerified(input)
	if err == nil || err.Error() != "timestamp too old" {
		t.Errorf("Expected 'timestamp too old' error with default tolerance, got: %v", err)
	}

	// Should succeed with 10 minute tolerance
	result, err = IsSignatureVerifiedWithTolerance(input, 10*time.Minute)
	if err != nil {
		t.Errorf("Unexpected error with 10 minute tolerance: %v", err)
	}
	if result == nil || !*result {
		t.Errorf("Expected verification to succeed with 10 minute tolerance")
	}
}

func TestConstants(t *testing.T) {
	if SlackRequestTimestampHeaderVariableName != "X-Slack-Request-Timestamp" {
		t.Errorf("SlackRequestTimestampHeaderVariableName = %v, want X-Slack-Request-Timestamp", SlackRequestTimestampHeaderVariableName)
	}

	if SlackRequestSignatureHeaderVariableName != "X-Slack-Signature" {
		t.Errorf("SlackRequestSignatureHeaderVariableName = %v, want X-Slack-Signature", SlackRequestSignatureHeaderVariableName)
	}

	if DefaultTimestampTolerance != 5*time.Minute {
		t.Errorf("DefaultTimestampTolerance = %v, want 5m", DefaultTimestampTolerance)
	}
}

// Benchmark tests
func BenchmarkIsSignatureVerified(b *testing.B) {
	signingSecret := "8f742231b10e8888abcd99yyyzzz85a5"
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	requestBody := `{"type":"url_verification","challenge":"test_challenge"}`

	baseString := fmt.Sprintf("v0:%s:%s", timestamp, requestBody)
	mac := hmac.New(sha256.New, []byte(signingSecret))
	mac.Write([]byte(baseString))
	signature := "v0=" + hex.EncodeToString(mac.Sum(nil))

	input := VerificationInput{
		Request: SlackRequest{
			Timestamp:   timestamp,
			Signature:   signature,
			RequestBody: requestBody,
		},
		Credentials: SlackCredentials{
			SignSecret: signingSecret,
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		IsSignatureVerified(input)
	}
}
