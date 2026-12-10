package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/Ishan-Gijavanekar/notification-service/internal/events"
)

type AccessResult struct {
	UserID     string `json:"userId"`
	Allowed    bool   `json:"allowed"`
	ReasonCode string `json:"reasonCode"`
}
type TaskClient struct {
	baseURL, token string
	client         *http.Client
}

func NewTaskClient(baseURL, token string, client *http.Client) *TaskClient {
	return &TaskClient{baseURL: strings.TrimRight(baseURL, "/"), token: token, client: client}
}

func (c *TaskClient) CheckAccess(ctx context.Context, event *events.Decoded, userIDs []string) (map[string]bool, error) {
	body, _ := json.Marshal(map[string]any{"workspaceId": event.Envelope.WorkspaceID, "projectId": event.Task.ProjectID, "taskId": event.Task.TaskID, "userIds": userIDs})
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/v1/notification-access/check", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+c.token)
	request.Header.Set("Content-Type", "application/json")
	response, err := c.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("task access unavailable: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("task access returned %d", response.StatusCode)
	}
	var payload struct {
		Results []AccessResult `json:"results"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode task access: %w", err)
	}
	allowed := make(map[string]bool, len(payload.Results))
	for _, result := range payload.Results {
		allowed[result.UserID] = result.Allowed
	}
	return allowed, nil
}
