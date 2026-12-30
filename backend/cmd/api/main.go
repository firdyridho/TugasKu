package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/firdyridho/pleriva/backend/internal/config"
	"github.com/firdyridho/pleriva/backend/internal/db"
	"github.com/firdyridho/pleriva/backend/internal/db/sqlc"
	"github.com/firdyridho/pleriva/backend/internal/modules/ai"
	"github.com/firdyridho/pleriva/backend/internal/modules/auth"
	"github.com/firdyridho/pleriva/backend/internal/modules/calendar"
	"github.com/firdyridho/pleriva/backend/internal/modules/categories"
	"github.com/firdyridho/pleriva/backend/internal/modules/courses"
	"github.com/firdyridho/pleriva/backend/internal/modules/dashboard"
	"github.com/firdyridho/pleriva/backend/internal/modules/export"
	"github.com/firdyridho/pleriva/backend/internal/modules/goals"
	"github.com/firdyridho/pleriva/backend/internal/modules/habits"
	"github.com/firdyridho/pleriva/backend/internal/modules/health"
	"github.com/firdyridho/pleriva/backend/internal/modules/monthly"
	"github.com/firdyridho/pleriva/backend/internal/modules/notes"
	"github.com/firdyridho/pleriva/backend/internal/modules/notifications"
	"github.com/firdyridho/pleriva/backend/internal/modules/organisations"
	"github.com/firdyridho/pleriva/backend/internal/modules/questions"
	"github.com/firdyridho/pleriva/backend/internal/modules/recurrence"
	"github.com/firdyridho/pleriva/backend/internal/modules/reflections"
	"github.com/firdyridho/pleriva/backend/internal/modules/routines"
	"github.com/firdyridho/pleriva/backend/internal/modules/tasks"
	"github.com/firdyridho/pleriva/backend/internal/modules/uploads"
	"github.com/firdyridho/pleriva/backend/internal/modules/users"
	"github.com/firdyridho/pleriva/backend/internal/shared/middleware"
	"github.com/firdyridho/pleriva/backend/internal/shared/storage"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.NewPool(ctx, cfg.DatabaseURL, cfg.DBMaxConns, cfg.DBMinConns)
	if err != nil {
		log.Fatalf("database connection error: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(pool, cfg.MigrationsDir); err != nil {
		log.Fatalf("migration error: %v", err)
	}

	queries := sqlc.New(pool)

	uploadStore, err := storage.NewLocalStore(cfg.UploadDir, cfg.MaxUploadSizeMB)
	if err != nil {
		log.Fatalf("upload storage initialization error: %v", err)
	}

	csrfMW := middleware.NewCSRFWithSameSite(cfg.CookieSecure, cfg.CookieSameSite)
	authMW := middleware.NewAuthWithSameSite(queries, cfg.CookieSecure, cfg.CookieSameSite)

	healthHandler := health.NewHandler(pool)
	authService := auth.NewService(pool, queries, cfg.DemoAccountEnabled)
	authHandler := auth.NewHandlerWithSameSite(authService, cfg.CookieSecure, cfg.CookieSameSite)
	usersService := users.NewService(queries)
	usersHandler := users.NewHandler(usersService)
	categoriesService := categories.NewService(pool, queries)
	categoriesHandler := categories.NewHandler(categoriesService)
	tasksService := tasks.NewService(pool, queries)
	tasksHandler := tasks.NewHandler(tasksService)
	coursesService := courses.NewService(queries)
	coursesHandler := courses.NewHandler(coursesService)
	orgsService := organisations.NewService(queries)
	orgsHandler := organisations.NewHandler(orgsService)
	uploadsService := uploads.NewService(queries)
	uploadsHandler := uploads.NewHandler(uploadsService, uploadStore)
	questionsService := questions.NewService(queries)
	questionsHandler := questions.NewHandler(questionsService, uploadStore)
	habitsService := habits.NewService(pool, queries)
	habitsHandler := habits.NewHandler(habitsService)
	routinesService := routines.NewService(queries)
	routinesHandler := routines.NewHandler(routinesService)
	goalsService := goals.NewService(queries)
	goalsHandler := goals.NewHandler(goalsService)
	monthlyService := monthly.NewService(pool, queries)
	monthlyHandler := monthly.NewHandler(monthlyService)
	calendarService := calendar.NewService(pool, queries)
	calendarHandler := calendar.NewHandler(calendarService)
	dashboardService := dashboard.NewService(queries, calendarService)
	dashboardHandler := dashboard.NewHandler(dashboardService)
	exportService := export.NewService(queries)
	exportHandler := export.NewHandler(exportService)
	aiService := ai.NewService(queries, cfg.NvidiaAPIKey, cfg.NvidiaPrimaryModel, cfg.NvidiaFallbackModel)
	aiHandler := ai.NewHandler(aiService)
	reflectionsService := reflections.NewService(queries)
	reflectionsHandler := reflections.NewHandler(reflectionsService)
	notesService := notes.NewService(queries)
	notesHandler := notes.NewHandler(notesService)
	recurrenceService := recurrence.NewService(pool, queries)
	recurrenceHandler := recurrence.NewHandler(recurrenceService)

	queueManager := notifications.NewAsynqManager(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB, cfg.AsynqEnabled)
	defer func() {
		if err := queueManager.Close(); err != nil {
			log.Printf("notifications queue close error: %v", err)
		}
	}()
	notificationsService := notifications.NewService(pool, queries, queueManager)
	notificationsHandler := notifications.NewHandler(notificationsService)

	healthHandler.SetRedisPinger(queueManager)
	tasksService.SetReminderCanceller(notificationsService)
	tasksService.SetHabitSyncHook(habitsService)
	habitsService.SetTaskSyncHook(tasksService)
	recurrenceService.SetHabitSyncHook(habitsService)
	coursesService.SetReminderCanceller(notificationsService)
	orgsService.SetReminderCanceller(notificationsService)
	calendarService.SetReminderCanceller(notificationsService)

	if queueManager.Enabled() {
		if err := queueManager.StartWorker(notificationsService.DispatchReminder); err != nil {
			log.Printf("WARNING: Redis/Asynq worker disabled (endpoint inti tetap aktif): %v", err)
		} else {
			log.Printf("Asynq reminder worker started (concurrency=2, queue=%s, redis=%s, db=%d)", notifications.ReminderQueueName, cfg.RedisAddr, cfg.RedisDB)
		}
	} else {
		log.Println("Asynq reminder worker disabled by ASYNQ_ENABLED=false")
	}

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(120 * time.Second))
	r.Use(middleware.NewCORS(cfg.FrontendOrigins))

	r.Get("/health", healthHandler.Check)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", healthHandler.Check)
		r.Get("/auth/csrf", csrfMW.IssueToken)

		r.Group(func(r chi.Router) {
			r.Use(csrfMW.Protect)
			r.Post("/auth/register", authHandler.Register)
			r.Post("/auth/login", authHandler.Login)
			r.Post("/auth/demo", authHandler.DemoLogin)
		})

		r.Group(func(r chi.Router) {
			r.Use(authMW.RequireAuth)
			r.Use(csrfMW.Protect)

			r.Get("/auth/me", authHandler.Me)
			r.Post("/auth/logout", authHandler.Logout)

			r.Patch("/users/profile", usersHandler.UpdateProfile)
			r.Patch("/users/password", usersHandler.ChangePassword)
			r.Get("/users/preferences", usersHandler.GetPreferences)
			r.Patch("/users/preferences", usersHandler.UpdatePreferences)

			r.Get("/categories", categoriesHandler.List)
			r.Post("/categories", categoriesHandler.Create)
			r.Patch("/categories/{id}", categoriesHandler.Update)
			r.Patch("/categories/{id}/archive", categoriesHandler.Archive)
			r.Delete("/categories/{id}", categoriesHandler.Delete)

			r.Get("/tasks", tasksHandler.List)
			r.Get("/tasks/inbox-count", tasksHandler.InboxCount)
			r.Get("/tasks/week-summary", tasksHandler.WeekSummary)
			r.Post("/tasks", tasksHandler.Create)
			r.Get("/tasks/{id}", tasksHandler.Get)
			r.Patch("/tasks/{id}", tasksHandler.Update)
			r.Patch("/tasks/{id}/archive", tasksHandler.Archive)
			r.Delete("/tasks/{id}", tasksHandler.Delete)
			r.Post("/tasks/{id}/complete", tasksHandler.Complete)
			r.Post("/tasks/{id}/reopen", tasksHandler.Reopen)
			r.Post("/tasks/{id}/convert-to-goal", tasksHandler.ConvertToGoal)
			r.Get("/tasks/{id}/sessions", tasksHandler.ListSessions)
			r.Post("/tasks/{id}/sessions", tasksHandler.CreateSession)
			r.Patch("/work-sessions/{id}", tasksHandler.UpdateSession)
			r.Delete("/work-sessions/{id}", tasksHandler.DeleteSession)
			r.Post("/tasks/{id}/checklists", tasksHandler.CreateChecklistItem)
			r.Patch("/task-checklists/{id}", tasksHandler.UpdateChecklistItem)
			r.Delete("/task-checklists/{id}", tasksHandler.DeleteChecklistItem)

			r.Get("/courses", coursesHandler.List)
			r.Post("/courses", coursesHandler.Create)
			r.Get("/courses/{id}", coursesHandler.Get)
			r.Patch("/courses/{id}", coursesHandler.Update)
			r.Patch("/courses/{id}/archive", coursesHandler.Archive)
			r.Delete("/courses/{id}", coursesHandler.Delete)
			r.Put("/courses/{id}/exams/{exam_type}", coursesHandler.UpsertExam)
			r.Post("/exams/{id}/links", coursesHandler.LinkExamItems)
			r.Delete("/exams/{id}/links", coursesHandler.UnlinkExamItems)

			r.Get("/questions", questionsHandler.List)
			r.Post("/questions", questionsHandler.Create)
			r.Patch("/questions/{id}", questionsHandler.Update)
			r.Delete("/questions/{id}", questionsHandler.Delete)
			r.Post("/questions/{id}/link-task", questionsHandler.LinkTask)
			r.Get("/questions/{id}/files/{side}/stream", questionsHandler.StreamSideFile)

			r.Get("/organisations", orgsHandler.List)
			r.Post("/organisations", orgsHandler.Create)
			r.Get("/organisations/{id}", orgsHandler.Get)
			r.Patch("/organisations/{id}", orgsHandler.Update)
			r.Patch("/organisations/{id}/archive", orgsHandler.Archive)
			r.Delete("/organisations/{id}", orgsHandler.Delete)
			r.Get("/organisations/{id}/agendas", orgsHandler.ListAgendas)
			r.Post("/organisations/{id}/agendas", orgsHandler.CreateAgenda)
			r.Patch("/org-agendas/{id}", orgsHandler.UpdateAgenda)
			r.Delete("/org-agendas/{id}", orgsHandler.DeleteAgenda)
			r.Get("/organisations/{id}/materials", orgsHandler.ListMaterials)
			r.Post("/organisations/{id}/materials", orgsHandler.CreateMaterial)
			r.Patch("/org-materials/{id}", orgsHandler.UpdateMaterial)
			r.Delete("/org-materials/{id}", orgsHandler.DeleteMaterial)

			r.Get("/uploads", uploadsHandler.List)
			r.Post("/uploads", uploadsHandler.Create)
			r.Get("/uploads/{id}", uploadsHandler.Get)
			r.Patch("/uploads/{id}", uploadsHandler.Update)
			r.Delete("/uploads/{id}", uploadsHandler.Delete)
			r.Get("/uploads/{id}/stream", uploadsHandler.Stream)
			r.Post("/uploads/{id}/link-task", uploadsHandler.LinkTask)

			r.Get("/habits", habitsHandler.List)
			r.Post("/habits", habitsHandler.Create)
			r.Get("/habits/{id}", habitsHandler.Get)
			r.Patch("/habits/{id}", habitsHandler.Update)
			r.Patch("/habits/{id}/archive", habitsHandler.Archive)
			r.Delete("/habits/{id}", habitsHandler.Delete)
			r.Post("/habits/{id}/logs", habitsHandler.CreateLog)
			r.Put("/habits/{id}/status", habitsHandler.SetDailyStatus)
			r.Delete("/habit-logs/{id}", habitsHandler.DeleteLog)
			r.Post("/habits/{id}/exceptions", habitsHandler.UpsertException)
			r.Delete("/habit-exceptions/{id}", habitsHandler.DeleteException)

			r.Get("/weekly-routines", routinesHandler.List)
			r.Post("/weekly-routines", routinesHandler.Create)
			r.Patch("/weekly-routines/{id}", routinesHandler.Update)
			r.Delete("/weekly-routines/{id}", routinesHandler.Delete)
			r.Post("/weekly-routines/{id}/copy-to-task", routinesHandler.CopyToTask)

			r.Get("/goals", goalsHandler.List)
			r.Post("/goals", goalsHandler.Create)
			r.Get("/goals/{id}", goalsHandler.Get)
			r.Patch("/goals/{id}", goalsHandler.Update)
			r.Patch("/goals/{id}/archive", goalsHandler.Archive)
			r.Delete("/goals/{id}", goalsHandler.Delete)
			r.Post("/goals/{id}/milestones", goalsHandler.CreateMilestone)
			r.Patch("/milestones/{id}", goalsHandler.UpdateMilestone)
			r.Delete("/milestones/{id}", goalsHandler.DeleteMilestone)

			r.Get("/monthly-plans/{year}/{month}", monthlyHandler.GetPlan)
			r.Patch("/monthly-plans/{year}/{month}", monthlyHandler.UpdatePlan)
			r.Get("/monthly-plans/{year}/{month}/sections", monthlyHandler.ListSections)
			r.Post("/monthly-plans/{year}/{month}/sections", monthlyHandler.CreateSection)
			r.Patch("/monthly-sections/{id}", monthlyHandler.UpdateSection)
			r.Delete("/monthly-sections/{id}", monthlyHandler.DeleteSection)
			r.Post("/monthly-plans/{year}/{month}/goals", monthlyHandler.CreateGoal)
			r.Patch("/monthly-goals/{id}", monthlyHandler.UpdateGoal)
			r.Delete("/monthly-goals/{id}", monthlyHandler.DeleteGoal)
			r.Post("/monthly-goals/{id}/carry-forward", monthlyHandler.CarryForward)
			r.Post("/monthly-goals/{id}/checklists", monthlyHandler.CreateChecklist)
			r.Patch("/monthly-checklists/{id}", monthlyHandler.UpdateChecklist)
			r.Delete("/monthly-checklists/{id}", monthlyHandler.DeleteChecklist)
			r.Post("/monthly-checklists/{id}/convert-to-task", monthlyHandler.ConvertChecklistToTask)
			r.Post("/monthly-checklists/{id}/link-task", monthlyHandler.LinkChecklistToTask)

			r.Get("/calendar", calendarHandler.GetCalendar)
			r.Get("/calendar/preferences", calendarHandler.GetPreferences)
			r.Patch("/calendar/preferences", calendarHandler.UpdatePreferences)
			r.Get("/personal-events", calendarHandler.ListPersonalEvents)
			r.Post("/personal-events", calendarHandler.CreatePersonalEvent)
			r.Patch("/personal-events/{id}", calendarHandler.UpdatePersonalEvent)
			r.Delete("/personal-events/{id}", calendarHandler.DeletePersonalEvent)

			r.Get("/dashboard/summary", dashboardHandler.GetSummary)

			r.Get("/export/csv/summary", exportHandler.Summary)
			r.Get("/export/csv", exportHandler.DownloadCSV)

			r.Post("/ai/chat", aiHandler.Chat)

			r.Get("/reflection-templates", reflectionsHandler.ListTemplates)
			r.Post("/reflection-templates", reflectionsHandler.CreateTemplate)
			r.Patch("/reflection-templates/{id}", reflectionsHandler.UpdateTemplate)
			r.Patch("/reflection-templates/{id}/archive", reflectionsHandler.ArchiveTemplate)
			r.Delete("/reflection-templates/{id}", reflectionsHandler.DeleteTemplate)

			r.Get("/reflections", reflectionsHandler.ListEntries)
			r.Post("/reflections", reflectionsHandler.CreateEntry)
			r.Get("/reflections/{id}", reflectionsHandler.GetEntry)
			r.Patch("/reflections/{id}", reflectionsHandler.UpdateEntry)
			r.Patch("/reflections/{id}/archive", reflectionsHandler.ArchiveEntry)
			r.Delete("/reflections/{id}", reflectionsHandler.DeleteEntry)

			r.Get("/notes", notesHandler.List)
			r.Post("/notes", notesHandler.Create)
			r.Get("/notes/{id}", notesHandler.Get)
			r.Patch("/notes/{id}", notesHandler.Update)
			r.Patch("/notes/{id}/archive", notesHandler.Archive)
			r.Delete("/notes/{id}", notesHandler.Delete)

			r.Put("/recurrence-rules/{id}", recurrenceHandler.UpdateRule)
			r.Delete("/recurrence-rules/{id}", recurrenceHandler.DeleteRule)
			r.Post("/recurrence-rules/{id}/occurrences/{date}/action", recurrenceHandler.HandleOccurrenceAction)

			r.Get("/reminders", notificationsHandler.ListReminders)
			r.Post("/reminders", notificationsHandler.CreateReminder)
			r.Patch("/reminders/{id}", notificationsHandler.UpdateReminder)
			r.Delete("/reminders/{id}", notificationsHandler.DeleteReminder)

			r.Get("/notifications", notificationsHandler.ListNotifications)
			r.Get("/notifications/unread-count", notificationsHandler.UnreadCount)
			r.Patch("/notifications/{id}/read", notificationsHandler.MarkRead)
			r.Post("/notifications/read-all", notificationsHandler.MarkAllRead)
			r.Delete("/notifications/{id}", notificationsHandler.DeleteNotification)
			r.Get("/notifications/preferences", notificationsHandler.GetPreferences)
			r.Patch("/notifications/preferences", notificationsHandler.UpdatePreferences)
		})
	})

	listenAddr := net.JoinHostPort(cfg.BindAddr, cfg.AppPort)
	srv := &http.Server{
		Addr:              listenAddr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("Pleriva API listening on %s (%s)", listenAddr, cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down Pleriva API gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
