package domain

type NotificationType string

const (
	NotificationTaskAssigned      NotificationType = "task_assigned"
	NotificationTaskUpdated       NotificationType = "task_updated"
	NotificationTaskCompleted     NotificationType = "task_completed"
	NotificationTaskDueSoon       NotificationType = "task_due_soon"
	NotificationTaskOverdue       NotificationType = "task_overdue"
	NotificationWorkspaceInvited  NotificationType = "workspace_invitation_sent"
	NotificationMemberAdded       NotificationType = "member_added"
	NotificationMentioned         NotificationType = "mention"
	NotificationTaskStatusChanged NotificationType = "task_status_changed"
	NotificationCommentAdded      NotificationType = "comment_added"
	NotificationSystem            NotificationType = "system"
)

func (t NotificationType) IsValid() bool {
	switch t {
	case NotificationCommentAdded,
		NotificationMemberAdded,
		NotificationMentioned,
		NotificationSystem,
		NotificationTaskAssigned,
		NotificationTaskCompleted,
		NotificationTaskDueSoon,
		NotificationTaskOverdue,
		NotificationTaskStatusChanged,
		NotificationTaskUpdated,
		NotificationWorkspaceInvited:

		return true

	default:
		return false
	}
}

func (t NotificationType) IsTaskUpdate() bool {
	switch t {
	case NotificationTaskAssigned,
		NotificationTaskCompleted,
		NotificationTaskUpdated,
		NotificationTaskDueSoon,
		NotificationTaskOverdue:

		return true

	default:
		return false
	}
}

func (t NotificationType) AllowSelfNotification() bool {
	switch t {
	case NotificationSystem,
		NotificationTaskDueSoon,
		NotificationTaskOverdue:

		return true

	default:
		return false
	}
}
