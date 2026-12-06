package main

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/slack-go/slack"
	"github.com/stretchr/testify/assert"
)

func newGetChannelHistoryRequest(arguments map[string]interface{}) mcp.CallToolRequest {
	return mcp.CallToolRequest{
		Params: struct {
			Name      string    `json:"name"`
			Arguments any       `json:"arguments,omitempty"`
			Meta      *mcp.Meta `json:"_meta,omitempty"`
		}{
			Name:      "get_channel_history",
			Arguments: arguments,
		},
	}
}

func TestHandler_GetChannelHistory(t *testing.T) {
	t.Run("can get channel history with messages", func(t *testing.T) {
		mockClient := &SlackClientMock{}

		history := &slack.GetConversationHistoryResponse{
			HasMore: true,
			Messages: []slack.Message{
				{
					Msg: slack.Msg{
						User:       "U1234567",
						Text:       "Thread parent message",
						Timestamp:  "1234567892.123456",
						ReplyCount: 2,
						ReplyUsers: []string{"U2345678", "U3456789"},
						Reactions: []slack.ItemReaction{
							{
								Name:  "thumbsup",
								Count: 2,
								Users: []string{"U2345678", "U3456789"},
							},
						},
					},
				},
				{
					Msg: slack.Msg{
						User:      "U2345678",
						Text:      "Message with link",
						Timestamp: "1234567891.123456",
						Attachments: []slack.Attachment{
							{
								Title:   "YouTube Video",
								FromURL: "https://www.youtube.com/watch?v=abc123",
							},
						},
					},
				},
			},
		}
		history.ResponseMetaData.NextCursor = "bmV4dF90czoxMjM0NTY3ODkw"

		expectedParams := &slack.GetConversationHistoryParameters{
			ChannelID: "C1234567",
			Limit:     100,
		}
		mockClient.On("GetConversationHistory", expectedParams).Return(history, nil)

		handler := &Handler{
			getClient: func(ctx context.Context) (SlackClient, error) {
				return mockClient, nil
			},
		}

		res, err := handler.GetChannelHistory(t.Context(), newGetChannelHistoryRequest(map[string]interface{}{
			"channel_id": "C1234567",
		}))
		assert.NoError(t, err)
		assert.False(t, res.IsError)

		var response map[string]interface{}
		err = json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &response)
		assert.NoError(t, err)

		messages := response["messages"].([]interface{})
		assert.Len(t, messages, 2)

		firstMsg := messages[0].(map[string]interface{})
		assert.Equal(t, "U1234567", firstMsg["user"])
		assert.Equal(t, "Thread parent message", firstMsg["text"])
		assert.Equal(t, "1234567892.123456", firstMsg["ts"])
		assert.Equal(t, float64(2), firstMsg["reply_count"])
		assert.Equal(t, []interface{}{"U2345678", "U3456789"}, firstMsg["reply_users"])
		reactions := firstMsg["reactions"].([]interface{})
		assert.Len(t, reactions, 1)
		reaction := reactions[0].(map[string]interface{})
		assert.Equal(t, "thumbsup", reaction["name"])
		assert.Equal(t, float64(2), reaction["count"])
		assert.NotContains(t, firstMsg, "attachments")

		secondMsg := messages[1].(map[string]interface{})
		assert.Equal(t, "U2345678", secondMsg["user"])
		assert.NotContains(t, secondMsg, "reply_count")
		assert.NotContains(t, secondMsg, "reactions")
		attachments := secondMsg["attachments"].([]interface{})
		assert.Len(t, attachments, 1)
		attachment := attachments[0].(map[string]interface{})
		assert.Equal(t, "YouTube Video", attachment["title"])
		assert.Equal(t, "https://www.youtube.com/watch?v=abc123", attachment["from_url"])

		assert.Equal(t, true, response["has_more"])
		assert.Equal(t, "bmV4dF90czoxMjM0NTY3ODkw", response["next_cursor"])

		mockClient.AssertExpectations(t)
	})

	t.Run("returns tool error when Slack API fails", func(t *testing.T) {
		mockClient := &SlackClientMock{}
		mockClient.On("GetConversationHistory", &slack.GetConversationHistoryParameters{
			ChannelID: "C1234567",
			Limit:     100,
		}).Return(nil, errors.New("channel not found: channel_not_found"))

		handler := &Handler{
			getClient: func(ctx context.Context) (SlackClient, error) {
				return mockClient, nil
			},
		}

		res, err := handler.GetChannelHistory(t.Context(), newGetChannelHistoryRequest(map[string]interface{}{
			"channel_id": "C1234567",
		}))
		assert.NoError(t, err)
		assert.True(t, res.IsError)
		assert.Equal(t, "channel not found: channel_not_found", res.Content[0].(mcp.TextContent).Text)

		mockClient.AssertExpectations(t)
	})

	t.Run("returns tool error when token is not configured", func(t *testing.T) {
		handler := &Handler{
			getClient: func(ctx context.Context) (SlackClient, error) {
				return nil, errors.New("token not found")
			},
		}

		res, err := handler.GetChannelHistory(t.Context(), newGetChannelHistoryRequest(map[string]interface{}{
			"channel_id": "C1234567",
		}))
		assert.NoError(t, err)
		assert.True(t, res.IsError)
		assert.Equal(t, ErrSlackTokenNotConfigured, res.Content[0].(mcp.TextContent).Text)
	})
}

func TestHandler_buildChannelHistoryParams(t *testing.T) {
	handler := &Handler{}

	t.Run("required parameters only", func(t *testing.T) {
		params, err := handler.buildChannelHistoryParams(buildChannelHistoryRequest{
			ChannelID: "C1234567",
			Limit:     100,
		})

		assert.NoError(t, err)
		assert.Equal(t, &slack.GetConversationHistoryParameters{
			ChannelID: "C1234567",
			Limit:     100,
		}, params)
	})

	t.Run("all parameters specified", func(t *testing.T) {
		params, err := handler.buildChannelHistoryParams(buildChannelHistoryRequest{
			ChannelID: "C1234567",
			Oldest:    "1234567890.123456",
			Latest:    "1234567899.123456",
			Inclusive: true,
			Limit:     50,
			Cursor:    "bmV4dF90czoxMjM0NTY3ODkw",
		})

		assert.NoError(t, err)
		assert.Equal(t, &slack.GetConversationHistoryParameters{
			ChannelID: "C1234567",
			Oldest:    "1234567890.123456",
			Latest:    "1234567899.123456",
			Inclusive: true,
			Limit:     50,
			Cursor:    "bmV4dF90czoxMjM0NTY3ODkw",
		}, params)
	})

	t.Run("validation errors", func(t *testing.T) {
		testCases := []struct {
			name      string
			request   buildChannelHistoryRequest
			expectErr string
		}{
			{
				"empty channel_id",
				buildChannelHistoryRequest{ChannelID: "", Limit: 100},
				"channel_id is required",
			},
			{
				"invalid channel_id format",
				buildChannelHistoryRequest{ChannelID: "invalid123", Limit: 100},
				"invalid channel ID format. Must start with 'C' (e.g., 'C1234567')",
			},
			{
				"invalid oldest format",
				buildChannelHistoryRequest{ChannelID: "C1234567", Oldest: "2024-01-01", Limit: 100},
				"oldest must be in format '1234567890.123456'",
			},
			{
				"invalid latest format",
				buildChannelHistoryRequest{ChannelID: "C1234567", Latest: "1234567890", Limit: 100},
				"latest must be in format '1234567890.123456'",
			},
			{
				"limit too low",
				buildChannelHistoryRequest{ChannelID: "C1234567", Limit: 0},
				"limit must be between 1 and 1000, got 0",
			},
			{
				"limit too high",
				buildChannelHistoryRequest{ChannelID: "C1234567", Limit: 1001},
				"limit must be between 1 and 1000, got 1001",
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := handler.buildChannelHistoryParams(tc.request)

				assert.Error(t, err)
				assert.Equal(t, tc.expectErr, err.Error())
			})
		}
	})
}
