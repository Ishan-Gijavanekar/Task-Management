package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Ishan-Gijavanekar/notification-service/internal/domain"

	"github.com/Ishan-Gijavanekar/notification-service/internal/repository"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type notificationStub struct {
	repository.NotificationRepository

	createCalls int

	created bool

	listFilter domain.NotificationFIlter
}

func (r *notificationStub) Create(
	_ context.Context,
	notification *domain.Notification,
) (*domain.Notification, bool, error) {

	r.createCalls++

	return notification, r.created, nil
}

func (r *notificationStub) List(
	_ context.Context,
	filter domain.NotificationFIlter,
) (*domain.NotificationPage, error) {

	r.listFilter = filter

	return &domain.NotificationPage{
		Notification: []domain.Notification{},
	}, nil
}

type preferencesStub struct {
	repository.PreferanceRepository

	preferences *domain.NotificationPreferances

	err error
}

func (r *preferencesStub) GetPreferences(
	_ context.Context,
	_ string,
) (*domain.NotificationPreferances, error) {

	if r.err != nil {
		return nil, r.err
	}

	return r.preferences, nil
}

func newTestService(
	t *testing.T,
	notificationRepo *notificationStub,
	preferencesRepo *preferencesStub,
) *Service {

	t.Helper()

	svc, err := New(
		notificationRepo,
		preferencesRepo,
	)

	if err != nil {
		t.Fatal(err)
	}

	svc.now = func() time.Time {
		return time.Date(
			2026, 11, 28,
			10, 30, 0, 0,
			time.UTC,
		)
	}

	return svc
}

func validNotificationInput() CreateNotificationInput {
	workspaceID := primitive.NewObjectID()

	taskID := primitive.NewObjectID()

	return CreateNotificationInput{
		EventID: "event-001",

		WorkspaceID: &workspaceID,

		taskID: &taskID,

		UserID:  "user-002",
		ActorID: "user-001",

		Type: domain.NotificationTaskAssigned,

		Title: "New task assigned",

		Message: "A new task has been assigned to you.",
	}
}

func TestCreateNotification(t *testing.T) {
	notificationRepo := &notificationStub{
		created: true,
	}

	preferencesRepo := &preferencesStub{
		err: domain.ErrNotFound,
	}

	svc := newTestService(
		t,
		notificationRepo,
		preferencesRepo,
	)

	result, err := svc.CreateNotification(
		context.Background(),
		validNotificationInput(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if !result.Created || result.Skipped {
		t.Fatal("expected notification to be created")
	}

	if result.Notification.SourceKey != "event:event-001" {
		t.Fatal("unexpected source key")
	}

	if result.Notification.Priority != domain.Medium {
		t.Fatal("expected default priority")
	}

	if result.Notification.ReadAt != nil {
		t.Fatal("new notification must be unread")
	}

	if notificationRepo.createCalls != 1 {
		t.Fatal("expected one repository call")
	}
}

func TestSkipSelfNotification(t *testing.T) {
	notificationRepo := &notificationStub{}

	preferencesRepo := &preferencesStub{
		err: domain.ErrNotFound,
	}

	svc := newTestService(
		t,
		notificationRepo,
		preferencesRepo,
	)

	input := validNotificationInput()

	input.ActorID = input.UserID

	result, err := svc.CreateNotification(
		context.Background(),
		input,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !result.Skipped {
		t.Fatal("expected notification to be skipped")
	}

	if result.Reason != SkipReasonSelfNotification {
		t.Fatal("unexpected skip reason")
	}

	if notificationRepo.createCalls != 0 {
		t.Fatal("repository must not be called")
	}
}

func TestSkipDisabledTaskUpdates(t *testing.T) {
	notificationRepo := &notificationStub{}

	preferences := domain.DefaultPreferances(
		"user-002",
	)

	preferences.TaskUpdates = false

	preferencesRepo := &preferencesStub{
		preferences: &preferences,
	}

	svc := newTestService(
		t,
		notificationRepo,
		preferencesRepo,
	)

	result, err := svc.CreateNotification(
		context.Background(),
		validNotificationInput(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if !result.Skipped {
		t.Fatal("expected notification to be skipped")
	}

	if result.Reason != SkipReasonPreferanceDisabled {
		t.Fatal("unexpected skip reason")
	}

	if notificationRepo.createCalls != 0 {
		t.Fatal("repository must not be called")
	}
}

func TestDuplicateNotification(t *testing.T) {
	notificationRepo := &notificationStub{
		created: false,
	}

	preferencesRepo := &preferencesStub{
		err: domain.ErrNotFound,
	}

	svc := newTestService(
		t,
		notificationRepo,
		preferencesRepo,
	)

	result, err := svc.CreateNotification(
		context.Background(),
		validNotificationInput(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Created || result.Skipped {
		t.Fatal("expected existing notification")
	}

	if result.Notification == nil {
		t.Fatal("expected existing notification record")
	}
}

func TestInvalidNotification(t *testing.T) {
	notificationRepo := &notificationStub{}

	preferencesRepo := &preferencesStub{
		err: domain.ErrNotFound,
	}

	svc := newTestService(
		t,
		notificationRepo,
		preferencesRepo,
	)

	input := validNotificationInput()

	input.UserID = ""

	_, err := svc.CreateNotification(
		context.Background(),
		input,
	)

	if !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf(
			"expected invalid argument, got %v",
			err,
		)
	}
}

func TestDefaultPreferences(t *testing.T) {
	svc := newTestService(
		t,
		&notificationStub{},
		&preferencesStub{
			err: domain.ErrNotFound,
		},
	)

	preferences, err := svc.GetPreferances(
		context.Background(),
		"user-001",
	)

	if err != nil {
		t.Fatal(err)
	}

	if !preferences.Mentions {
		t.Fatal("mentions must be enabled")
	}

	if !preferences.TaskUpdates {
		t.Fatal("task updates must be enabled")
	}

	if preferences.EmailEnabled {
		t.Fatal("email must be disabled")
	}
}

func TestListNotificationsEnforcesOwnership(
	t *testing.T,
) {

	notificationRepo := &notificationStub{}

	svc := newTestService(
		t,
		notificationRepo,
		&preferencesStub{},
	)

	_, err := svc.ListNotifications(
		context.Background(),
		"authenticated-user",
		domain.NotificationFIlter{
			UserID: "another-user",
			Limit:  500,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if notificationRepo.listFilter.UserID != "authenticated-user" {
		t.Fatal("recipient ownership was not enforced")
	}

	if notificationRepo.listFilter.Limit != domain.MaxPageLimit {
		t.Fatal("maximum pagination limit was not enforced")
	}
}

func TestCreateNotificationPreferenceFailure(
	t *testing.T,
) {

	expectedErr := errors.New(
		"database unavailable",
	)

	notificationRepo := &notificationStub{}

	svc := newTestService(
		t,
		notificationRepo,
		&preferencesStub{
			err: expectedErr,
		},
	)

	_, err := svc.CreateNotification(
		context.Background(),
		validNotificationInput(),
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf(
			"expected database error, got %v",
			err,
		)
	}

	if notificationRepo.createCalls != 0 {
		t.Fatal("notification must not be persisted")
	}
}
