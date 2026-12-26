// Package server конфигурирует HTTP сервер, роутинг и инициализирует зависимости.
package server

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	redisclient "github.com/redis/go-redis/v9"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/config"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/account"
	aifeature "github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/ai"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/appconfig"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/assignments"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/attendance"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/auth"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/chat"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/complaints"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/courses"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/dictionary"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/feed"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/files"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/flashcards"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/grades"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/groups"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/lessons"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/live"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/notifications"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/parents"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/quizzes"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/realtime"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/reports"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/tgbot"
	googleinfra "github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/google"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/minio"
	openaiinfra "github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/openai"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/postgres"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/queue"
	redisinfra "github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/redis"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/sms"
	telegraminfra "github.com/mahmudovbahrom555-lab/study_in/backend/internal/infrastructure/telegram"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/middleware"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/pkg/jwt"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/pkg/response"
)

// Server инкапсулирует зависимости HTTP сервера.
type Server struct {
	cfg      *config.Config
	log      *slog.Logger
	db       *sqlx.DB
	redis    *redisclient.Client
	router   *chi.Mux
	server   *http.Server
	aiSvc    *aifeature.Service
	filesSvc *files.Service
	chatSvc  *chat.Service
	// lessonsSvc — напоминания «урок через час» (RunLessonReminders).
	lessonsSvc *lessons.Service
	// parentSvc — итог недели родителям (RunWeeklyDigests).
	parentSvc *parents.Service
}

// New создаёт сервер с подключёнными middleware и роутами.
func New(cfg *config.Config, log *slog.Logger, db *sqlx.DB, rc *redisclient.Client) *Server {
	s := &Server{cfg: cfg, log: log, db: db, redis: rc}
	s.setupRouter()
	s.server = &http.Server{
		Addr:              ":" + cfg.Server.Port,
		Handler:           s.router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	return s
}

func (s *Server) setupRouter() {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recovery(s.log))
	r.Use(middleware.Logging(s.log))
	r.Use(chimw.Timeout(60 * time.Second))
	r.Use(middleware.LimitBody)

	allowedOrigins := s.cfg.Server.AllowedOrigins
	if len(allowedOrigins) == 0 {
		allowedOrigins = []string{"*"}
	}
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// --- Инициализация зависимостей ---
	jwtManager := jwt.NewManager(
		s.cfg.JWT.AccessSecret,
		s.cfg.JWT.RefreshSecret,
		s.cfg.JWT.AccessTTL,
		s.cfg.JWT.RefreshTTL,
	)

	// Async task queue — SMS and push go through Asynq (backed by Redis).
	queueClient := queue.NewClient(s.cfg.Redis.Addr, s.cfg.Redis.Password)

	var directSMS sms.Sender
	if s.cfg.SMS.Provider == "eskiz" {
		directSMS = sms.NewEskizSender(s.cfg.SMS.EskizEmail, s.cfg.SMS.EskizPassword, s.cfg.SMS.EskizFrom)
	} else {
		directSMS = sms.NewMockSender()
	}
	// Worker picks up SMS tasks from the queue and calls directSMS.Send.
	// In server we only enqueue — actual delivery is async.
	smsSender := &asyncSMSSender{q: queueClient, fallback: directSMS}

	rateLimiter := redisinfra.NewRateLimiter(s.redis)
	authRepo := postgres.NewAuthRepository(s.db)
	authService := auth.NewService(authRepo, smsSender, jwtManager, rateLimiter).
		WithDevCode(s.cfg.SMS.DevCode).
		WithConsentRecorder(postgres.NewConsentRepository(s.db))
	if s.cfg.Google.ClientID != "" {
		authService.WithGoogleVerifier(googleinfra.NewVerifier(s.cfg.Google.ClientID))
	} else {
		s.log.Warn("GOOGLE_CLIENT_ID not set: Google sign-in disabled")
	}
	if s.cfg.SMS.DevCode != "" {
		s.log.Warn("SMS_DEV_CODE enabled: fixed verification code for all phones (dev only)")
	}
	if n := len(s.cfg.SMS.TestAccounts); n > 0 {
		authService.WithTestAccounts(s.cfg.SMS.TestAccounts)
		s.log.Info("test accounts with a fixed sign-in code", slog.Int("count", n))
	}
	authHandler := auth.NewHandler(authService, jwtManager)

	// Telegram-бот: коды входа бесплатно, вместо SMS.
	var tgHandler *tgbot.Handler
	var tgNotify *tgbot.Service // уведомления дублируются в бот (ниже, с notifications)
	// Жалобы сохраняются всегда; сообщение владельцам с кнопками — если настроен бот.
	complaintService := complaints.NewService(postgres.NewComplaintRepository(s.db))
	if tc := s.cfg.Telegram; tc.BotToken != "" && tc.WebhookSecret != "" {
		bot := telegraminfra.NewBot(tc.BotToken)
		tgService := tgbot.NewService(postgres.NewTelegramRepository(s.db), bot, activeCodes{authRepo}).
			WithAdmins(tc.AdminChatIDs).
			WithCallbacks(complaintService)
		complaintService.WithNotifier(tgService)
		tgNotify = tgService
		authService.WithTelegram(tgService, "https://t.me/"+tc.BotUsername)
		tgHandler = tgbot.NewHandler(tgService, tc.WebhookSecret)
		if tc.WebhookURL != "" {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			if err := bot.SetWebhook(ctx, tc.WebhookURL, tc.WebhookSecret); err != nil {
				s.log.Warn("telegram setWebhook failed", slog.String("error", err.Error()))
			}
			cancel()
		}
	} else {
		s.log.Warn("TELEGRAM_BOT_TOKEN/TELEGRAM_WEBHOOK_SECRET not set: Telegram sign-in disabled")
	}
	complaintHandler := complaints.NewHandler(complaintService)

	// Чат класса (docs/design/CHAT.md); события — через hub (realtime) ниже.
	s.chatSvc = chat.NewService(postgres.NewChatRepository(s.db), rateLimiter)
	chatHandler := chat.NewHandler(s.chatSvc)

	groupRepo := postgres.NewGroupRepository(s.db)

	// Реальное время: одно соединение на приложение (docs/design/LIVE-QUIZ.md).
	hub := realtime.NewHub(groupAudience{groupRepo})
	s.chatSvc.WithPublisher(chatPublisher{hub})
	wsHandler := realtime.NewHandler(hub, redisinfra.NewWSTickets(s.redis), wsOrigins(allowedOrigins))
	groupService := groups.NewService(groupRepo).WithUnread(s.chatSvc)
	groupHandler := groups.NewHandler(groupService)

	feedRepo := postgres.NewFeedRepository(s.db)
	feedService := feed.NewService(feedRepo, groupRepo)
	feedHandler := feed.NewHandler(feedService)

	minioClient, err := minio.New(s.cfg.S3)
	if err != nil {
		s.log.Warn("MinIO unavailable, file uploads disabled", slog.String("err", err.Error()))
	}
	var minioSigner assignments.Signer
	var minioStore assignments.ObjectStore
	if minioClient != nil {
		minioSigner = minioClient
		minioStore = minioClient
		authService.WithAvatarStorage(minioClient)
		groupService.WithAvatarSigner(minioClient)
		complaintService.WithPhotoSigner(minioClient)
	} else {
		minioSigner = noopSigner{}
		minioStore = noopStore{}
	}
	// Единый модуль файлов (G10): загрузка отдельно, прикрепление — атомарно с сущностью.
	fileRepo := postgres.NewFileRepository(s.db)
	var fileStore files.ObjectStore = noopStore{}
	if minioClient != nil {
		fileStore = minioClient
	}
	s.filesSvc = files.NewService(fileRepo, fileStore, minioSigner)
	filesHandler := files.NewHandler(s.filesSvc)

	accountHandler := account.NewHandler(account.NewService(postgres.NewAccountRepository(s.db), fileStore))

	assignRepo := postgres.NewAssignmentRepository(s.db)
	assignService := assignments.NewService(assignRepo, groupRepo, minioSigner, minioStore, fileRepo).
		WithChanges(groupChanges{hub})
	assignHandler := assignments.NewHandler(assignService)

	quizRepo := postgres.NewQuizRepository(s.db)
	// observer wired after aiService is constructed below
	quizService := quizzes.NewService(quizRepo, groupRepo, nil).
		WithChanges(groupChanges{hub}).
		WithKinds(slices.Contains(s.cfg.App.Features, "quiz_kinds")).
		WithKindsV2(slices.Contains(s.cfg.App.Features, "quiz_kinds_v2")).
		WithTimer(slices.Contains(s.cfg.App.Features, "quiz_timer")).
		WithAudio(fileAdapter{repo: fileRepo, svc: s.filesSvc})
	quizHandler := quizzes.NewHandler(quizService)

	gradeRepo := postgres.NewGradeRepository(s.db)
	gradeService := grades.NewService(gradeRepo, groupRepo)
	gradeHandler := grades.NewHandler(gradeService)

	attendanceRepo := postgres.NewAttendanceRepository(s.db)
	attendanceService := attendance.NewService(attendanceRepo, groupRepo)
	attendanceHandler := attendance.NewHandler(attendanceService)

	parentRepo := postgres.NewParentRepository(s.db)
	parentService := parents.NewService(parentRepo, gradeRepo, attendanceRepo, groupMemberAdapter{groupRepo}).
		// Конструктор отдаёт интерфейс assignments.Repository; задания для
		// родителя — отдельный метод того же репозитория.
		WithHomework(postgres.NewAssignmentRepository(s.db).(parents.HomeworkReader))
	parentHandler := parents.NewHandler(parentService)

	reportRepo := postgres.NewReportRepository(s.db)
	reportService := reports.NewService(reportRepo)
	reportHandler := reports.NewHandler(reportService, reportRepo, parentRepo)

	notifRepo := postgres.NewNotificationRepository(s.db)
	notifService := notifications.NewService(notifRepo, &pushEnqueuer{q: queueClient})
	groupService.WithNotifier(notifService)                // заявка ребёнка → родителю
	s.parentSvc = parentService.WithNotifier(notifService) // итог недели родителю
	if tgNotify != nil {
		notifService.WithTelegram(tgNotify, "https://mamu.education")
	}
	// События: заявка → репетитору, задание и проверка → ученику, сдача →
	// репетитору, пропуск/опоздание → родителю.
	groupService.WithEvents(notifService)
	assignService.WithEvents(notifService)
	attendanceService.WithEvents(notifService)
	notifHandler := notifications.NewHandler(notifService)
	s.lessonsSvc = lessons.NewService(postgres.NewLessonRepository(s.db), notifService)
	lessonsHandler := lessons.NewHandler(s.lessonsSvc)
	flashcardsSvc := flashcards.NewService(postgres.NewFlashcardRepository(s.db), groupRepo)
	flashcardsHandler := flashcards.NewHandler(flashcardsSvc)

	// ── AI layer ────────────────────────────────────────────────────────────────
	openaiClient := openaiinfra.NewClient(
		s.cfg.AI.OpenAI.APIKey,
		s.cfg.AI.OpenAI.Model,
		s.cfg.AI.OpenAI.EmbeddingModel,
	)
	aiDocRepo := postgres.NewAIDocumentRepository(s.db)
	aiJobRepo := postgres.NewAIJobRepository(s.db)
	aiSessRepo := postgres.NewAISessionRepository(s.db)
	aiTokenRepo := postgres.NewAITokenRepository(s.db)
	aiMasteryRepo := postgres.NewAIMasteryRepository(s.db)
	aiGamifRepo := postgres.NewAIGamificationRepository(s.db)
	aiTopicRepo := postgres.NewAITopicRepository(s.db)
	aiQuizCreator := &aiQuizCreatorAdapter{quizRepo: quizRepo, topicRepo: aiTopicRepo}
	aiInsightsRepo := postgres.NewInsightsRepository(s.db)
	aiFeedbackRepo := postgres.NewQuizFeedbackRepository(s.db)
	aiGenSessRepo := postgres.NewAIGenerationSessionRepository(s.db)
	aiRecRepo := postgres.NewRecommendationRepository(s.db)

	var aiObjectStore aifeature.ObjectStore
	if minioClient != nil {
		aiObjectStore = minioClient
	} else {
		aiObjectStore = noopAIStore{}
	}

	// Шлюз ИИ: функция работает, только если включена флагом APP_FEATURES и
	// задан ключ OpenAI; лимиты — в месяц на пользователя.
	aiGate := aifeature.NewGate(s.cfg.App.Features,
		map[string]int{
			aifeature.FeatureQuizDraft:  s.cfg.AI.QuizMonthlyLimit,
			aifeature.FeatureWordLookup: s.cfg.AI.WordMonthlyLimit,
		},
		aiTokenRepo, openaiClient.IsConfigured)

	s.aiSvc = aifeature.NewService(
		aiDocRepo, aiJobRepo, aiSessRepo, aiTokenRepo,
		aiMasteryRepo, aiGamifRepo, aiTopicRepo, aiQuizCreator, aiObjectStore,
		aiInsightsRepo, aiFeedbackRepo, aiGenSessRepo, aiRecRepo,
		openaiClient,
		aifeature.ServiceConfig{
			Model:            s.cfg.AI.OpenAI.Model,
			MonthlyTokensMax: s.cfg.AI.OpenAI.MonthlyTokensMax,
			ChunkSize:        s.cfg.AI.ChunkSize,
			ChunkOverlap:     s.cfg.AI.ChunkOverlap,
		},
	).WithGate(aiGate)

	// Wire SM-2 observer now that aiService is ready.
	quizService.SetObserver(s.aiSvc)
	quizService.SetPublishObserver(s.aiSvc)
	// Очки и серия дней: тест, карточки, домашнее задание.
	quizService.WithXP(s.aiSvc)
	assignService.WithXP(s.aiSvc)
	flashcardsSvc.WithXP(s.aiSvc)

	var aiUploader aifeature.DocumentUploader
	if minioClient != nil {
		aiUploader = minioClient
	}
	aiHandler := aifeature.NewHandler(s.aiSvc, aiUploader, &aiQueueEnqueuerAdapter{q: queueClient}, s.cfg.AI.MaxDocSizeBytes).
		WithDrafter(aifeature.NewQuizDrafter(aiGate, openaiClient, quizRepo, aiTokenRepo, aiGenSessRepo).
			WithKinds(slices.Contains(s.cfg.App.Features, "quiz_kinds"), slices.Contains(s.cfg.App.Features, "quiz_kinds_v2")))

	// Мой словарь (docs/design/DICTIONARY.md) — под флагом dictionary.
	dictionaryOn := slices.Contains(s.cfg.App.Features, "dictionary")
	dictionaryHandler := dictionary.NewHandler(dictionary.NewService(postgres.NewDictionaryRepository(s.db), groupRepo).
		WithTranslator(aifeature.NewWordLookup(aiGate, openaiClient, aiTokenRepo)).
		WithXP(s.aiSvc))

	// Курсы с видео (docs/design/COURSES.md) — до проверки с центром только под флагом.
	coursesOn := slices.Contains(s.cfg.App.Features, "courses")
	coursesHandler := courses.NewHandler(courses.NewService(postgres.NewCourseRepository(s.db), groupRepo).
		WithFiles(fileAdapter{repo: fileRepo, svc: s.filesSvc}).
		WithResults(quizRepo, authRepo))

	// --- Маршруты ---
	r.Handle("/metrics", promhttp.Handler())
	accountHandler.RegisterPage(r)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", s.handleHealth)
		r.Get("/version", s.handleVersion)

		// Проверка сертификата по QR — без входа.
		if coursesOn {
			coursesHandler.RegisterPublicRoutes(r)
		}
		appconfig.NewHandler(appconfig.Config{
			MinVersion:   s.cfg.App.MinVersion,
			Features:     s.cfg.App.Features,
			CommunityURL: s.cfg.App.CommunityURL,
		}).RegisterRoutes(r)
		authHandler.RegisterRoutes(r)
		if tgHandler != nil {
			tgHandler.RegisterRoutes(r)
		}

		r.Group(func(r chi.Router) {
			r.Use(middleware.Auth(jwtManager))
			r.Use(middleware.Metrics)
			accountHandler.RegisterRoutes(r)
			wsHandler.RegisterTicketRoute(r)
			chatHandler.RegisterRoutes(r)
			groupHandler.RegisterRoutes(r)
			complaintHandler.RegisterRoutes(r)
			feedHandler.RegisterRoutes(r)
			filesHandler.RegisterRoutes(r)
			assignHandler.RegisterRoutes(r)
			if slices.Contains(s.cfg.App.Features, "live_quiz") {
				live.NewHandler(live.NewService(postgres.NewLiveRepository(s.db), quizRepo, groupRepo,
					hub, gradeService, s.aiSvc)).RegisterRoutes(r)
			}
			if coursesOn {
				coursesHandler.RegisterRoutes(r)
			}
			if dictionaryOn {
				dictionaryHandler.RegisterRoutes(r)
			}
			quizHandler.RegisterRoutes(r)
			gradeHandler.RegisterRoutes(r)
			attendanceHandler.RegisterRoutes(r)
			parentHandler.RegisterRoutes(r)
			notifHandler.RegisterRoutes(r)
			lessonsHandler.RegisterRoutes(r)
			flashcardsHandler.RegisterRoutes(r)
			aiHandler.RegisterRoutes(r)
			reportHandler.RegisterRoutes(r)
		})
	})

	// /api/v1/ws — мимо тайм-аута 60 с и учёта запросов: соединение живёт часами.
	root := chi.NewRouter()
	root.Use(chimw.RequestID)
	root.Use(middleware.RealIP)
	root.Use(middleware.Recovery(s.log))
	root.Get("/api/v1/ws", wsHandler.Connect)
	root.Mount("/", r)
	s.router = root
}

// groupMemberAdapter adapts groups.Repository to parents.GroupMemberLister.
type groupMemberAdapter struct{ r groups.Repository }

func (a groupMemberAdapter) ListGroupsByStudent(ctx context.Context, studentID uuid.UUID) ([]*domain.Group, error) {
	return a.r.ListStudentGroups(ctx, studentID)
}

func (a groupMemberAdapter) ListSchedule(ctx context.Context, groupID uuid.UUID) ([]domain.ScheduleSlot, error) {
	return a.r.ListSchedule(ctx, groupID)
}

func (a groupMemberAdapter) ListMembers(ctx context.Context, groupID uuid.UUID) ([]*domain.GroupMemberDetail, error) {
	return a.r.ListMembers(ctx, groupID)
}

// noopSigner and noopStore are used when MinIO is unavailable (e.g., local dev without S3_ENDPOINT).
type noopSigner struct{}

func (noopSigner) PresignedGetURL(_ context.Context, key, _ string) (string, error) { return key, nil }

type noopStore struct{}

func (noopStore) PutObject(_ context.Context, _ string, _ io.Reader, _ int64, _ string) error {
	return nil
}

func (noopStore) RemoveObject(_ context.Context, _ string) error { return nil }

// fileCleanupInterval — как часто удалять загруженные, но не прикреплённые файлы.
const fileCleanupInterval = time.Hour

// RunFileCleanup раз в час удаляет файлы, не прикреплённые за сутки
// (прерванная сдача ДЗ, заменённые при пересдаче). Блокирует до отмены ctx.
func (s *Server) RunFileCleanup(ctx context.Context) {
	t := time.NewTicker(fileCleanupInterval)
	defer t.Stop()
	for {
		n, err := s.filesSvc.CleanupPending(ctx, time.Now())
		if err != nil {
			s.log.Error("file cleanup failed", slog.String("err", err.Error()))
		} else if n > 0 {
			s.log.Info("file cleanup", slog.Int("removed", n))
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// RunChatCleanup раз в минуту удаляет истёкшие сообщения чата (срок жизни —
// настройка класса). Чтение и так не показывает истёкшее — очистка убирает
// данные физически. Блокирует до отмены ctx.
func (s *Server) RunChatCleanup(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		n, err := s.chatSvc.DeleteExpired(ctx)
		if err != nil {
			s.log.Error("chat cleanup failed", slog.String("err", err.Error()))
		} else if n > 0 {
			s.log.Info("chat cleanup", slog.Int("removed", n))
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// activeCodes отдаёт боту действующий код входа: если человек сначала
// запросил код, а потом поделился номером в боте, бот пришлёт этот код.
type activeCodes struct{ repo *postgres.AuthRepository }

func (a activeCodes) ActiveCode(ctx context.Context, phone string) (string, bool, error) {
	vc, err := a.repo.GetLatestVerificationCode(ctx, phone)
	if err != nil || vc == nil || vc.Used || time.Now().After(vc.ExpiresAt) {
		return "", false, err
	}
	return vc.Code, true, nil
}

// asyncSMSSender satisfies sms.Sender by enqueuing tasks via Asynq.
// Falls back to directSMS when the queue is unavailable (dev/test).
type asyncSMSSender struct {
	q interface {
		EnqueueSMS(ctx context.Context, phone, message string) error
	}
	fallback sms.Sender
}

func (a *asyncSMSSender) Send(ctx context.Context, phone, message string) error {
	if err := a.q.EnqueueSMS(ctx, phone, message); err != nil {
		// Queue unavailable — fall back to synchronous send.
		return a.fallback.Send(ctx, phone, message)
	}
	return nil
}

// pushEnqueuer satisfies notifications.TaskEnqueuer via queue.Client.
type pushEnqueuer struct{ q *queue.Client }

func (p *pushEnqueuer) EnqueuePush(ctx context.Context, token, title, body string, data any) error {
	return p.q.EnqueuePush(ctx, queue.PushPayload{Token: token, Title: title, Body: body, Data: data})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	checks := map[string]string{"server": "ok", "database": "ok", "redis": "ok"}
	healthy := true

	if err := s.db.PingContext(r.Context()); err != nil {
		checks["database"] = "fail"
		healthy = false
	}
	if err := s.redis.Ping(r.Context()).Err(); err != nil {
		checks["redis"] = "fail"
		healthy = false
	}

	status := "ok"
	if !healthy {
		status = "degraded"
	}
	body := map[string]any{"status": status, "checks": checks}
	if !healthy {
		response.Status(w, http.StatusServiceUnavailable, body)
		return
	}
	response.OK(w, body)
}

func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	response.OK(w, map[string]any{"version": s.cfg.Server.Version, "env": s.cfg.Server.Env})
}

// AIProcessor returns a queue.AIProcessor adapter backed by the AI service.
// Returns nil when the AI service was not initialised (no DB / no setup).
func (s *Server) AIProcessor() queue.AIProcessor {
	if s.aiSvc == nil {
		return nil
	}
	return &aiProcessorAdapter{svc: s.aiSvc}
}

// ─── AI adapters ──────────────────────────────────────────────────────────────

// aiProcessorAdapter satisfies queue.AIProcessor using the AI service.
type aiProcessorAdapter struct{ svc *aifeature.Service }

func (a *aiProcessorAdapter) ProcessDocument(ctx context.Context, docID uuid.UUID) error {
	return a.svc.ProcessDocument(ctx, docID)
}

func (a *aiProcessorAdapter) GenerateQuizByPayload(ctx context.Context, p queue.AIGenerateQuizPayload) error {
	return a.svc.GenerateQuizFromPayload(ctx,
		p.DocumentID, p.GroupID, p.TeacherID, p.JobID,
		p.Title, p.NumQuestions, p.CEFRLevel, p.Subject,
	)
}

// aiQueueEnqueuerAdapter satisfies aifeature.QueueEnqueuer using queue.Client.
type aiQueueEnqueuerAdapter struct{ q *queue.Client }

func (e *aiQueueEnqueuerAdapter) EnqueueAIProcessDocument(docID, jobID string) error {
	return e.q.EnqueueAIProcessDocument(docID, jobID)
}

func (e *aiQueueEnqueuerAdapter) EnqueueAIGenerateQuiz(p aifeature.GenerateQuizJobPayload) error {
	return e.q.EnqueueAIGenerateQuiz(queue.AIGenerateQuizPayload{
		DocumentID:   p.DocumentID,
		GroupID:      p.GroupID,
		TeacherID:    p.TeacherID,
		JobID:        p.JobID,
		Title:        p.Title,
		NumQuestions: p.NumQuestions,
		CEFRLevel:    p.CEFRLevel,
		Subject:      p.Subject,
	})
}

// aiQuizCreatorAdapter satisfies aifeature.QuizCreator using quizzes.Repository.
type aiQuizCreatorAdapter struct {
	quizRepo  quizzes.Repository
	topicRepo *postgres.AITopicRepository
}

func (c *aiQuizCreatorAdapter) CreateQuizWithQuestions(ctx context.Context, req aifeature.QuizCreateRequest) (uuid.UUID, error) {
	quizID := uuid.New()
	now := time.Now()
	q := &domain.Quiz{
		ID:          quizID,
		GroupID:     req.GroupID,
		TeacherID:   req.TeacherID,
		Title:       req.Title,
		MaxAttempts: 1,
		IsPublished: false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := c.quizRepo.CreateQuiz(ctx, q); err != nil {
		return uuid.Nil, err
	}
	for i, gq := range req.Questions {
		qID := uuid.New()
		exp := gq.Explanation
		question := &domain.Question{
			ID:          qID,
			QuizID:      quizID,
			Body:        gq.Text,
			Explanation: &exp,
			Position:    int16(i + 1),
			Points:      1,
		}
		if err := c.quizRepo.CreateQuestion(ctx, question); err != nil {
			return uuid.Nil, err
		}
		for j, opt := range gq.Options {
			o := &domain.Option{
				ID:         uuid.New(),
				QuestionID: qID,
				Body:       opt.Text,
				IsCorrect:  opt.IsCorrect,
				Position:   int16(j + 1),
			}
			if err := c.quizRepo.CreateOption(ctx, o); err != nil {
				return uuid.Nil, err
			}
		}
		for _, tagName := range gq.TopicTags {
			tag, err := c.topicRepo.UpsertTopic(ctx, tagName, nil)
			if err == nil && tag != nil {
				_ = c.topicRepo.LinkQuestionTopics(ctx, qID, []uuid.UUID{tag.ID})
			}
		}
	}
	return quizID, nil
}

// noopAIStore satisfies aifeature.ObjectStore when MinIO is unavailable.
type noopAIStore struct{}

func (noopAIStore) GetObject(_ context.Context, _ string) ([]byte, error) { return nil, nil }

// Start запускает HTTP сервер. Блокирующий вызов.
func (s *Server) Start() error {
	s.log.Info("starting http server",
		slog.String("port", s.cfg.Server.Port),
		slog.String("env", s.cfg.Server.Env),
	)
	if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Shutdown корректно останавливает сервер с таймаутом.
func (s *Server) Shutdown(ctx context.Context) error {
	s.log.Info("shutting down http server")
	return s.server.Shutdown(ctx)
}

// RunWeeklyDigests по воскресеньям после 19:00 (Ташкент) шлёт родителям итог недели.
func (s *Server) RunWeeklyDigests(ctx context.Context) {
	loc, err := time.LoadLocation("Asia/Tashkent")
	if err != nil {
		loc = time.FixedZone("UZT", 5*3600)
	}
	s.parentSvc.RunWeeklyDigests(ctx, s.log, loc)
}

// RunLessonReminders раз в минуту напоминает ученикам о занятии через час.
// Блокирует до отмены ctx.
func (s *Server) RunLessonReminders(ctx context.Context) {
	s.lessonsSvc.Run(ctx, s.log)
}

// fileAdapter — общее хранилище files для разделов, которые прикрепляют
// файлы: записи к тестам (quizzes.AudioFiles), материалы уроков (courses.Files).
type fileAdapter struct {
	repo *postgres.FileRepository
	svc  *files.Service
}

func (a fileAdapter) GetFile(ctx context.Context, id uuid.UUID) (*domain.File, error) {
	fs, err := a.repo.GetByIDs(ctx, []uuid.UUID{id})
	if err != nil || len(fs) == 0 {
		return nil, err
	}
	return fs[0], nil
}

func (a fileAdapter) MarkAttached(ctx context.Context, id uuid.UUID) error {
	return a.repo.MarkAttached(ctx, id)
}

func (a fileAdapter) SignedURL(ctx context.Context, f *domain.File) (string, error) {
	return a.svc.SignedURL(ctx, f)
}

// groupAudience — кому события группы: репетитор и ученики (realtime.Audience).
type groupAudience struct{ r groups.Repository }

func (a groupAudience) GroupAudience(ctx context.Context, groupID uuid.UUID) ([]uuid.UUID, error) {
	g, err := a.r.GetGroupByID(ctx, groupID)
	if err != nil || g == nil {
		return nil, err
	}
	members, err := a.r.ListMembers(ctx, groupID)
	if err != nil {
		return nil, err
	}
	out := []uuid.UUID{g.TeacherID}
	for _, m := range members {
		out = append(out, m.StudentID)
	}
	return out, nil
}

// groupChanges — «задания группы изменились» в поток реального времени:
// приложение ученика перечитывает список (assignments.GroupChanges,
// quizzes.GroupChanges).
type groupChanges struct{ hub *realtime.Hub }

func (g groupChanges) AssignmentsChanged(ctx context.Context, groupID uuid.UUID) {
	g.hub.PublishGroup(ctx, groupID, realtime.Event{Type: "assignments.changed", GroupID: groupID.String()})
}

// chatPublisher — события чата в общий поток реального времени (chat.Publisher).
type chatPublisher struct{ hub *realtime.Hub }

func (p chatPublisher) Publish(ctx context.Context, groupID uuid.UUID, e chat.Event) {
	p.hub.PublishGroup(ctx, groupID, realtime.Event{Type: e.Type, GroupID: e.GroupID, Data: e.Data})
}

// wsOrigins — хосты сайтов из SERVER_ALLOWED_ORIGINS для проверки Origin у
// WebSocket («https://mamu.education» → «mamu.education»); пусто — любой.
func wsOrigins(allowed []string) []string {
	var hosts []string
	for _, o := range allowed {
		if o == "*" {
			return []string{"*"}
		}
		if u, err := url.Parse(o); err == nil && u.Host != "" {
			hosts = append(hosts, u.Host)
		}
	}
	if len(hosts) == 0 {
		return []string{"*"}
	}
	return hosts
}
