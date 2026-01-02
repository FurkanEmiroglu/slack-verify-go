# slack-verify-go

A lightweight, production-ready Go library for verifying Slack request signatures.

[![Go Reference](https://pkg.go.dev/badge/github.com/FurkanEmiroglu/slack-verify-go.svg)](https://pkg.go.dev/github.com/FurkanEmiroglu/slack-verify-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/FurkanEmiroglu/slack-verify-go)](https://goreportcard.com/report/github.com/FurkanEmiroglu/slack-verify-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## Overview

This library implements Slack's request signature verification process to ensure that requests to your application genuinely come from Slack. It protects against replay attacks and unauthorized requests.

## Features

- ✅ Full implementation of Slack's signature verification algorithm
- ✅ Replay attack protection with configurable timestamp tolerance
- ✅ Zero dependencies (uses only Go standard library)
- ✅ Simple, clean API
- ✅ Well-tested and production-ready
- ✅ Comprehensive documentation

## Installation

```bash
go get github.com/FurkanEmiroglu/slack-verify-go
```

## Quick Start

```go
package main

import (
    "fmt"
    "io"
    "net/http"

    slackverify "github.com/FurkanEmiroglu/slack-verify-go"
)

func slackWebhookHandler(w http.ResponseWriter, r *http.Request) {
    // Read the request body
    body, err := io.ReadAll(r.Body)
    if err != nil {
        http.Error(w, "Bad request", http.StatusBadRequest)
        return
    }
    defer r.Body.Close()

    // Prepare verification input
    input := slackverify.VerificationInput{
        Request: slackverify.SlackRequest{
            Timestamp:   r.Header.Get(slackverify.SlackRequestTimestampHeaderVariableName),
            Signature:   r.Header.Get(slackverify.SlackRequestSignatureHeaderVariableName),
            RequestBody: string(body),
        },
        Credentials: slackverify.SlackCredentials{
            SignSecret: "your-slack-signing-secret",
        },
    }

    // Verify the signature
    verified, err := slackverify.Verify(input)
    if err != nil {
        http.Error(w, fmt.Sprintf("Verification error: %v", err), http.StatusUnauthorized)
        return
    }

    if !verified {
        http.Error(w, "Invalid signature", http.StatusUnauthorized)
        return
    }

    // Request is verified - process it
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("OK"))
}

func main() {
    http.HandleFunc("/slack/events", slackWebhookHandler)
    http.ListenAndServe(":8080", nil)
}
```

## Usage

### Basic Verification

The simplest way to verify a request:

```go
verified, err := slackverify.Verify(input)
if err != nil {
    // Handle error (e.g., invalid timestamp, timestamp too old)
    return
}

if !verified {
    // Signature doesn't match
    return
}

// Request is verified and safe to process
```

### Using the Original API

If you prefer the original API that returns a pointer:

```go
verified, err := slackverify.IsSignatureVerified(input)
if err != nil {
    // Handle error
    return
}

if verified != nil && *verified {
    // Request is verified
}
```

### Custom Timestamp Tolerance

By default, requests older than 5 minutes are rejected. You can customize this:

```go
import "time"

verified, err := slackverify.IsSignatureVerifiedWithTolerance(
    input,
    10 * time.Minute, // Allow requests up to 10 minutes old
)
```

## How It Works

The library implements Slack's signature verification process:

1. **Timestamp Validation**: Ensures the `X-Slack-Request-Timestamp` header contains a valid Unix timestamp
2. **Replay Protection**: Rejects requests older than the configured tolerance (default: 5 minutes)
3. **Signature Computation**: Creates a base string from the timestamp and request body, then computes an HMAC SHA256 hash using your signing secret
4. **Signature Comparison**: Uses constant-time comparison to check if the computed signature matches the `X-Slack-Signature` header

## API Reference

### Types

#### `SlackRequest`
```go
type SlackRequest struct {
    Timestamp   string // X-Slack-Request-Timestamp header value
    Signature   string // X-Slack-Signature header value
    RequestBody string // Raw request body
}
```

#### `SlackCredentials`
```go
type SlackCredentials struct {
    SignSecret string // Your Slack app's signing secret
}
```

#### `VerificationInput`
```go
type VerificationInput struct {
    Request     SlackRequest
    Credentials SlackCredentials
}
```

### Functions

#### `Verify(input VerificationInput) (bool, error)`
Verifies a Slack request signature and returns a simple boolean.

#### `IsSignatureVerified(input VerificationInput) (*bool, error)`
Original API that returns a pointer to boolean. Maintained for backwards compatibility.

#### `IsSignatureVerifiedWithTolerance(input VerificationInput, tolerance time.Duration) (*bool, error)`
Verifies with a custom timestamp tolerance.

### Constants

- `SlackRequestTimestampHeaderVariableName`: `"X-Slack-Request-Timestamp"`
- `SlackRequestSignatureHeaderVariableName`: `"X-Slack-Signature"`
- `DefaultTimestampTolerance`: `5 * time.Minute`

## Finding Your Signing Secret

1. Go to your [Slack App settings](https://api.slack.com/apps)
2. Select your app
3. Navigate to **Basic Information**
4. Scroll to **App Credentials**
5. Copy the **Signing Secret**

## Security Considerations

- Always use HTTPS in production
- Never commit your signing secret to version control
- Use environment variables or secret management systems for credentials
- The library uses constant-time comparison to prevent timing attacks
- Timestamp validation protects against replay attacks

## Examples

See the [examples](examples/) directory for complete working examples:

- [HTTP Server](examples/http-server/) - Complete HTTP server with Slack webhook verification
- [Gin Framework](examples/gin-framework/) - Integration with Gin web framework

## Contributing

Contributions are welcome! Please read [CONTRIBUTING.md](CONTRIBUTING.md) for details on our code of conduct and the process for submitting pull requests.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Links

- [Slack API Documentation - Verifying requests](https://api.slack.com/authentication/verifying-requests-from-slack)
- [Go Package Documentation](https://pkg.go.dev/github.com/FurkanEmiroglu/slack-verify-go)

## Support

If you encounter any issues or have questions, please [open an issue](https://github.com/FurkanEmiroglu/slack-verify-go/issues) on GitHub.
