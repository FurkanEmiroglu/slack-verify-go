# HTTP Server Example

This example demonstrates how to use `slack-verify-go` with a standard Go HTTP server.

## Running the Example

1. Set your Slack signing secret as an environment variable:

```bash
export SLACK_SIGNING_SECRET="your-slack-signing-secret"
```

2. Run the server:

```bash
go run main.go
```

3. The server will start on port 8080 (or the port specified in the `PORT` environment variable).

## Testing with ngrok

To test with actual Slack events, you'll need to expose your local server to the internet:

1. Install [ngrok](https://ngrok.com/)

2. Start ngrok:

```bash
ngrok http 8080
```

3. Copy the HTTPS URL (e.g., `https://abc123.ngrok.io`)

4. In your Slack app settings:
   - Go to **Event Subscriptions**
   - Set the Request URL to `https://abc123.ngrok.io/slack/events`
   - Slack will send a challenge request to verify the URL

## How It Works

The example:
1. Reads the Slack signing secret from an environment variable
2. Sets up an HTTP handler for `/slack/events`
3. Validates that requests are POST requests
4. Reads the request body and headers
5. Uses `slack-verify-go` to verify the request signature
6. Logs the verification result and processes verified requests
