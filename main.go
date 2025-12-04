package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/slack-go/slack"
)

func main() {
	// Define flags
	token := flag.String("token", "", "Slack API Token (xoxp-...)")
	channelID := flag.String("channel", "", "Channel ID to delete messages from")
	userID := flag.String("user", "", "Filter by User ID (optional)")
	keyword := flag.String("keyword", "", "Filter by keyword in message text (optional)")
	dryRun := flag.Bool("dry-run", false, "If true, only list messages that would be deleted without deleting them")

	// Date filters (format: YYYY-MM-DD)
	afterDateStr := flag.String("after", "", "Delete messages after this date (YYYY-MM-DD)")
	beforeDateStr := flag.String("before", "", "Delete messages before this date (YYYY-MM-DD)")

	flag.Parse()

	if *token == "" {
		*token = os.Getenv("SLACK_TOKEN")
	}

	if *token == "" || *channelID == "" {
		fmt.Println("Usage: go run main.go -token=<token> -channel=<channelID> [options]")
		flag.PrintDefaults()
		os.Exit(1)
	}

	api := slack.New(*token)

	// Parse dates if provided
	var afterTime, beforeTime time.Time
	var err error

	if *afterDateStr != "" {
		afterTime, err = time.Parse("2006-01-02", *afterDateStr)
		if err != nil {
			log.Fatalf("Invalid after date format: %v", err)
		}
	}

	if *beforeDateStr != "" {
		beforeTime, err = time.Parse("2006-01-02", *beforeDateStr)
		if err != nil {
			log.Fatalf("Invalid before date format: %v", err)
		}
	}

	fmt.Printf("Fetching messages from channel %s...\n", *channelID)

	// Pagination parameters
	var cursor string
	deletedCount := 0
	processedCount := 0

	for {
		// Get history
		params := &slack.GetConversationHistoryParameters{
			ChannelID: *channelID,
			Cursor:    cursor,
			Limit:     100,
		}

		history, err := api.GetConversationHistory(params)
		if err != nil {
			log.Fatalf("Error fetching history: %v", err)
		}

		for _, msg := range history.Messages {
			processedCount++
			shouldDelete := true

			// Filter by User
			if *userID != "" && msg.User != *userID {
				shouldDelete = false
			}

			// Filter by Keyword
			if *keyword != "" && !strings.Contains(msg.Text, *keyword) {
				shouldDelete = false
			}

			// Parse message timestamp
			tsParts := strings.Split(msg.Timestamp, ".")
			if len(tsParts) > 0 {
				// Convert string timestamp to int64 seconds
				// Slack timestamps are like "1678888888.000200"
				// We just take the part before the dot
				var tsSeconds int64
				fmt.Sscanf(tsParts[0], "%d", &tsSeconds)
				msgTime := time.Unix(tsSeconds, 0)

				// Filter by Date
				if !afterTime.IsZero() && msgTime.Before(afterTime) {
					shouldDelete = false
				}
				if !beforeTime.IsZero() && msgTime.After(beforeTime) {
					shouldDelete = false
				}
			}

			if shouldDelete {
				if *dryRun {
					fmt.Printf("[DRY RUN] Would delete message: [%s] %s: %s\n", msg.Timestamp, msg.User, truncate(msg.Text, 50))
					deletedCount++
				} else {
					_, _, err := api.DeleteMessage(*channelID, msg.Timestamp)
					if err != nil {
						fmt.Printf("Failed to delete message %s: %v\n", msg.Timestamp, err)
					} else {
						fmt.Printf("Deleted message: [%s]\n", msg.Timestamp)
						deletedCount++
						// Rate limiting handling - sleep a bit
						time.Sleep(time.Millisecond * 800) // Tier 3 is 50+ per minute, but let's be safe
					}
				}
			}
		}

		cursor = history.ResponseMetaData.NextCursor
		if cursor == "" {
			break
		}
	}

	if *dryRun {
		fmt.Printf("\n[DRY RUN] Completed. Found %d messages matching criteria out of %d processed.\n", deletedCount, processedCount) // deletedCount is 0 in dry run logic above, let's fix that logic slightly for reporting
	} else {
		fmt.Printf("\nCompleted. Deleted %d messages out of %d processed.\n", deletedCount, processedCount)
	}
}

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max] + "..."
	}
	return s
}
