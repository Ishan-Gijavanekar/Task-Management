package events

import "time"

type TaskPayload struct {
	TaskID             string     `json:"taskId"`
	ProjectID          string     `json:"projectId"`
	Title              string     `json:"title"`
	AssigneeID         string     `json:"assigneeId,omitempty"`
	PreviousAssigneeID string     `json:"previousAssigneeId,omitempty"`
	ReporterID         string     `json:"reporterId"`
	Status             string     `json:"status"`
	PreviousStatus     string     `json:"previousStatus,omitempty"`
	Priority           string     `json:"priority"`
	Archived           bool       `json:"archived"`
	DueDate            *time.Time `json:"dueDate,omitempty"`
	PreviousDueDate    *time.Time `json:"previousDueDate,omitempty"`
}

type CommentPayload struct {
	CommentID  string   `json:"commentId"`
	TaskID     string   `json:"taskId"`
	ProjectID  string   `json:"projectId"`
	AuthorID   string   `json:"authorId"`
	MentionIDs []string `json:"mentionIds,omitempty"`
	Deleted    bool     `json:"deleted"`
}
