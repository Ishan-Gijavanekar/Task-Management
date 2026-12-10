package events

import "strings"

const (
	TaskCreated       = "task.created"
	TaskUpdated       = "task.updated"
	TaskAssigned      = "task.assigned"
	TaskStatusChanged = "task.status_changed"
	TaskArchived      = "task.archived"
	TaskRestored      = "task.restored"
	TaskReordered     = "task.reordered"
	TaskBatchUpdated  = "task.batch_updated"

	CommentCreated = "comment.created"
	CommentUpdated = "comment.updated"
	CommentDeleted = "comment.deleted"

	SchemaVersion     = 1
	SourceTaskService = "task-service"
	SubjectPrefix     = "events."
)

func Subject(kind string) string { return SubjectPrefix + kind + ".v1" }

func TypeFromSubject(subject string) (string, bool) {
	if !strings.HasPrefix(subject, SubjectPrefix) || !strings.HasSuffix(subject, ".v1") {
		return "", false
	}
	kind := strings.TrimSuffix(strings.TrimPrefix(subject, SubjectPrefix), ".v1")
	return kind, IsSupported(kind)
}

func IsSupported(kind string) bool {
	switch kind {
	case TaskCreated, TaskUpdated, TaskAssigned, TaskStatusChanged, TaskArchived,
		TaskRestored, TaskReordered, TaskBatchUpdated, CommentCreated, CommentUpdated, CommentDeleted:
		return true
	default:
		return false
	}
}
