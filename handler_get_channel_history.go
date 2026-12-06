package main

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/slack-go/slack"
)

// GetChannelHistoryResponse represents the response structure for get_channel_history
type GetChannelHistoryResponse struct {
	Messages   []ThreadMessage `json:"messages"`
	HasMore    bool            `json:"has_more"`
	NextCursor string          `json:"next_cursor,omitempty"`
}

var slackTimestampPattern = regexp.MustCompile(`^\d{10}\.\d{6}$`)

// GetChannelHistory handles the get_channel_history tool call
func (h *Handler) GetChannelHistory(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	client, err := h.getClient(ctx)
	if err != nil {
		return mcp.NewToolResultError(ErrSlackTokenNotConfigured), nil
	}

	params, err := h.buildChannelHistoryParams(buildChannelHistoryRequest{
		ChannelID: request.GetString("channel_id", ""),
		Oldest:    request.GetString("oldest", ""),
		Latest:    request.GetString("latest", ""),
		Inclusive: request.GetBool("inclusive", false),
		Limit:     request.GetInt("limit", 100),
		Cursor:    request.GetString("cursor", ""),
	})
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	history, err := client.GetConversationHistory(params)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	response := h.convertToChannelHistoryResponse(history)

	jsonData, err := json.Marshal(response)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to marshal response: %v", err)), nil
	}

	return mcp.NewToolResultText(string(jsonData)), nil
}

type buildChannelHistoryRequest struct {
	ChannelID string
	Oldest    string
	Latest    string
	Inclusive bool
	Limit     int
	Cursor    string
}

func (h *Handler) buildChannelHistoryParams(request buildChannelHistoryRequest) (*slack.GetConversationHistoryParameters, error) {
	if request.ChannelID == "" {
		return nil, fmt.Errorf("channel_id is required")
	}
	if !strings.HasPrefix(request.ChannelID, "C") {
		return nil, fmt.Errorf("invalid channel ID format. Must start with 'C' (e.g., 'C1234567')")
	}

	if request.Oldest != "" && !slackTimestampPattern.MatchString(request.Oldest) {
		return nil, fmt.Errorf("oldest must be in format '1234567890.123456'")
	}
	if request.Latest != "" && !slackTimestampPattern.MatchString(request.Latest) {
		return nil, fmt.Errorf("latest must be in format '1234567890.123456'")
	}

	if request.Limit < 1 || request.Limit > 1000 {
		return nil, fmt.Errorf("limit must be between 1 and 1000, got %d", request.Limit)
	}

	return &slack.GetConversationHistoryParameters{
		ChannelID: request.ChannelID,
		Oldest:    request.Oldest,
		Latest:    request.Latest,
		Inclusive: request.Inclusive,
		Limit:     request.Limit,
		Cursor:    request.Cursor,
	}, nil
}

func (h *Handler) convertToChannelHistoryResponse(history *slack.GetConversationHistoryResponse) *GetChannelHistoryResponse {
	response := &GetChannelHistoryResponse{
		Messages:   make([]ThreadMessage, 0, len(history.Messages)),
		HasMore:    history.HasMore,
		NextCursor: history.ResponseMetaData.NextCursor,
	}

	for _, msg := range history.Messages {
		response.Messages = append(response.Messages, convertMessage(msg))
	}

	return response
}
