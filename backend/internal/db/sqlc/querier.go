package sqlc

import (
	"context"

	"github.com/google/uuid"
)

type Querier interface {
	ArchiveCategory(ctx context.Context, arg ArchiveCategoryParams) (Category, error)
	ArchiveTask(ctx context.Context, arg ArchiveTaskParams) (Task, error)
	CancelFuturePlannedWorkSessionsByTask(ctx context.Context, arg CancelFuturePlannedWorkSessionsByTaskParams) (int64, error)
	ClearTasksCategoryByUser(ctx context.Context, arg ClearTasksCategoryByUserParams) error
	CompleteTask(ctx context.Context, arg CompleteTaskParams) (Task, error)
	CountAllCategoriesByUser(ctx context.Context, userID uuid.UUID) (int64, error)
	CountInboxTasksByUser(ctx context.Context, userID uuid.UUID) (int64, error)
	CountTasksByUser(ctx context.Context, arg CountTasksByUserParams) (int64, error)
	CreateCategory(ctx context.Context, arg CreateCategoryParams) (Category, error)
	CreateChecklistItem(ctx context.Context, arg CreateChecklistItemParams) (TaskChecklistItem, error)
	CreateTask(ctx context.Context, arg CreateTaskParams) (Task, error)
	CreateUser(ctx context.Context, arg CreateUserParams) (User, error)
	CreateUserPreferences(ctx context.Context, arg CreateUserPreferencesParams) (UserPreference, error)
	CreateUserSession(ctx context.Context, arg CreateUserSessionParams) (UserSession, error)
	CreateWorkSession(ctx context.Context, arg CreateWorkSessionParams) (TaskWorkSession, error)
	DeleteChecklistItem(ctx context.Context, arg DeleteChecklistItemParams) (int64, error)
	DeleteExpiredSessionsByUser(ctx context.Context, userID uuid.UUID) error
	DeleteSessionByTokenHash(ctx context.Context, arg DeleteSessionByTokenHashParams) error
	DeleteWorkSession(ctx context.Context, arg DeleteWorkSessionParams) (int64, error)
	FindOverlappingWorkSessions(ctx context.Context, arg FindOverlappingWorkSessionsParams) ([]FindOverlappingWorkSessionsRow, error)
	GetActiveSessionByTokenHash(ctx context.Context, tokenHash string) (UserSession, error)
	GetCategoryByID(ctx context.Context, arg GetCategoryByIDParams) (Category, error)
	GetChecklistItemByID(ctx context.Context, arg GetChecklistItemByIDParams) (TaskChecklistItem, error)
	GetTaskByID(ctx context.Context, arg GetTaskByIDParams) (GetTaskByIDRow, error)
	GetUserByEmail(ctx context.Context, email string) (User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (User, error)
	GetUserPreferences(ctx context.Context, userID uuid.UUID) (UserPreference, error)
	GetWorkSessionByID(ctx context.Context, arg GetWorkSessionByIDParams) (TaskWorkSession, error)
	ListCategoriesByUser(ctx context.Context, arg ListCategoriesByUserParams) ([]Category, error)
	ListChecklistItemsByTask(ctx context.Context, arg ListChecklistItemsByTaskParams) ([]TaskChecklistItem, error)
	ListTasksByUser(ctx context.Context, arg ListTasksByUserParams) ([]ListTasksByUserRow, error)
	ListWeekDaySummaryByUser(ctx context.Context, arg ListWeekDaySummaryByUserParams) ([]ListWeekDaySummaryByUserRow, error)
	ListWorkSessionsByTask(ctx context.Context, arg ListWorkSessionsByTaskParams) ([]TaskWorkSession, error)
	ReopenTask(ctx context.Context, arg ReopenTaskParams) (Task, error)
	SoftDeleteCategory(ctx context.Context, arg SoftDeleteCategoryParams) (int64, error)
	SoftDeleteTask(ctx context.Context, arg SoftDeleteTaskParams) (int64, error)
	UpdateCategory(ctx context.Context, arg UpdateCategoryParams) (Category, error)
	UpdateChecklistItem(ctx context.Context, arg UpdateChecklistItemParams) (TaskChecklistItem, error)
	UpdateTask(ctx context.Context, arg UpdateTaskParams) (Task, error)
	UpdateUserPassword(ctx context.Context, arg UpdateUserPasswordParams) error
	UpdateUserPreferences(ctx context.Context, arg UpdateUserPreferencesParams) (UserPreference, error)
	UpdateUserProfile(ctx context.Context, arg UpdateUserProfileParams) (User, error)
	UpdateWorkSession(ctx context.Context, arg UpdateWorkSessionParams) (TaskWorkSession, error)
}

var _ Querier = (*Queries)(nil)
