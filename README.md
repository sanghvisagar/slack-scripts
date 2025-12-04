# Slack Message Deletion Tool

This tool allows you to bulk delete messages from a Slack channel or DM based on various filters.

## Prerequisites

- Go installed on your machine.
- A Slack App with a User OAuth Token.

## Slack App Permissions

Your Slack App needs the following **User Token Scopes**:

- `channels:history` (to read public channel messages)
- `groups:history` (to read private channel messages)
- `im:history` (to read DM messages)
- `mpim:history` (to read Group DM messages)
- `chat:write` (to delete messages)

## Installation

1. Clone this repository.
2. Install dependencies:
   ```bash
   go mod tidy
   ```

## Usage

You can run the script directly using `go run main.go`.

### Basic Usage

```bash
go run main.go -token="xoxp-your-token" -channel="C12345678"
```

### Options

| Flag | Description |
|------|-------------|
| `-token` | Your Slack User OAuth Token (starts with `xoxp-`). Can also be set via `SLACK_TOKEN` env var. |
| `-channel` | The Channel ID to delete messages from (Required). |
| `-user` | Filter messages by User ID (e.g., `U12345678`). |
| `-keyword` | Filter messages containing this keyword. |
| `-after` | Delete messages sent after this date (YYYY-MM-DD). |
| `-before` | Delete messages sent before this date (YYYY-MM-DD). |
| `-dry-run` | If set, lists messages that *would* be deleted without actually deleting them. |

### Examples

**Dry run (check what will be deleted):**
```bash
go run main.go -token="xoxp-..." -channel="C12345" -user="U12345" -dry-run
```

**Delete all messages from a specific user:**
```bash
go run main.go -token="xoxp-..." -channel="C12345" -user="U12345"
```

**Delete messages containing "confidential" before 2023:**
```bash
go run main.go -token="xoxp-..." -channel="C12345" -keyword="confidential" -before="2023-01-01"
```

## Finding IDs

- **Channel ID**: Right-click the channel name in Slack -> Copy Link. The ID is the last part of the URL (e.g., `C12345678`).
- **User ID**: Click on a user's profile -> Click the three dots -> Copy Member ID.
