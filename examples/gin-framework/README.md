# Gin Framework Example

This example demonstrates how to use `slack-verify-go` with the [Gin](https://github.com/gin-gonic/gin) web framework as a middleware.

## Running the Example

1. Install dependencies:

```bash
go mod download
```

2. Set your Slack signing secret as an environment variable:

```bash
export SLACK_SIGNING_SECRET="your-slack-signing-secret"
```

3. Run the server:

```bash
go run main.go
```

4. The server will start on port 8080 (or the port specified in the `PORT` environment variable).

## Features

This example includes:
- **Middleware approach**: Signature verification is handled by a Gin middleware
- **Path-based filtering**: Only `/slack/*` POST endpoints are verified
- **Context passing**: Verified request body is stored in Gin context for handlers
- **Clean separation**: Verification logic is separated from business logic

## Testing with ngrok

To test with actual Slack events:

1. Install [ngrok](https://ngrok.com/)

2. Start ngrok:

```bash
ngrok http 8080
```

3. Copy the HTTPS URL and configure it in your Slack app's Event Subscriptions

## Middleware Benefits

Using the middleware approach:
- Automatically protects all Slack endpoints
- Keeps handlers clean and focused on business logic
- Easy to add additional Slack endpoints without repeating verification code
- Request body is validated once and made available to all handlers
