// Package config загружает и валидирует конфигурацию приложения.
// Источники: .env файл и переменные окружения.
// Переменные окружения имеют приоритет над .env.
package config

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config содержит всю конфигурацию приложения.
// Каждая секция — отдельная подсистема.
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	S3       S3Config
	SMS      SMSConfig
	FCM      FCMConfig
	Sentry   SentryConfig
	Log      LogConfig
	AI       AIConfig
	App      AppConfig
	Google   GoogleConfig
	Telegram TelegramConfig
}

// TelegramConfig — бот MaMu Learn: коды входа в Telegram вместо SMS.
// Пустой BotToken — вход через Telegram выключен.
type TelegramConfig struct {
	BotToken      string // TELEGRAM_BOT_TOKEN — от @BotFather, только в .env.prod
	BotUsername   string // TELEGRAM_BOT_USERNAME — без @, для ссылки t.me/<бот>
	WebhookURL    string // TELEGRAM_WEBHOOK_URL — https://<api>/api/v1/telegram/webhook
	WebhookSecret string // TELEGRAM_WEBHOOK_SECRET — случайная строка, генерируется на сервере
	// TELEGRAM_ADMIN_CHAT_IDS — чаты владельцев через запятую: сюда бот шлёт жалобы.
	AdminChatIDs []int64
}

// GoogleConfig — вход через Google. Пустой ClientID — вход выключен.
type GoogleConfig struct {
	ClientID string // GOOGLE_CLIENT_ID: OAuth-клиент «Web application»
}

// AppConfig — настройки мобильного приложения, меняются без релиза в стор.
type AppConfig struct {
	MinVersion string   // APP_MIN_VERSION: ниже — экран «Обновите приложение»
	Features   []string // APP_FEATURES: включённые фичи через запятую, например "quizzes"
	// APP_COMMUNITY_URL: группа репетиторов в Telegram (https://t.me/…).
	// Пусто — пункта «Сообщество» в приложении нет.
	CommunityURL string
}

type ServerConfig struct {
	Port           string
	Env            string // development, staging, production
	Version        string
	AllowedOrigins []string
}

func (s ServerConfig) IsProduction() bool {
	return s.Env == "production"
}

type DatabaseConfig struct {
	URL      string
	MaxConns int
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type JWTConfig struct {
	AccessSecret  string
	RefreshSecret string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
}

type S3Config struct {
	Endpoint string
	// PublicEndpoint — адрес MinIO, которым подписываются ссылки для клиентов.
	// Сервер ходит в MinIO по Endpoint (в Docker — «minio:9000»), а телефон
	// такой адрес не видит. Пусто = Endpoint.
	PublicEndpoint string
	// PublicUseSSL — https для ссылок по PublicEndpoint (в проде он за Caddy с
	// TLS, а сервер ходит в хранилище по http внутри Docker).
	PublicUseSSL bool
	AccessKey    string
	SecretKey    string
	Bucket       string
	UseSSL       bool
	Region       string
}

type SMSConfig struct {
	Provider string // mock, eskiz
	DevCode  string // фиксированный код входа для разработки; пусто = случайный
	// AUTH_TEST_ACCOUNTS — «+998900000001=123456,…»: номера с постоянным кодом,
	// без SMS/Telegram. Для проверяющих Google Play и автотестов (Maestro).
	TestAccounts  map[string]string
	EskizEmail    string
	EskizPassword string
	EskizFrom     string
}

type FCMConfig struct {
	CredentialsPath string
	ProjectID       string
}

type SentryConfig struct {
	DSN string
}

type LogConfig struct {
	Level  string // debug, info, warn, error
	Format string // text, json
}

type OpenAIConfig struct {
	APIKey           string
	Model            string
	EmbeddingModel   string
	MonthlyTokensMax int // per user, 0 = unlimited
}

type AIConfig struct {
	OpenAI          OpenAIConfig
	MaxDocSizeBytes int64 // max PDF size
	ChunkSize       int   // words per chunk
	ChunkOverlap    int   // words overlapping between chunks
	// QuizMonthlyLimit — тестов от ИИ по теме/тексту в месяц на репетитора (0 — без лимита).
	QuizMonthlyLimit int
	// WordMonthlyLimit — подборов перевода в «Мой словарь» в месяц на ученика.
	WordMonthlyLimit int
}

// Load читает .env (если есть) и переменные окружения, возвращает Config.
func Load() (*Config, error) {
	v := viper.New()

	v.SetConfigName(".env")
	v.SetConfigType("env")
	v.AddConfigPath(".")
	v.AddConfigPath("./backend")
	v.AddConfigPath("../")

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Значения по умолчанию
	v.SetDefault("SERVER_PORT", "8080")
	v.SetDefault("SERVER_ENV", "development")
	v.SetDefault("SERVER_VERSION", "0.1.0")
	v.SetDefault("SERVER_ALLOWED_ORIGINS", "*")
	v.SetDefault("DATABASE_MAX_CONNS", 25)
	v.SetDefault("REDIS_DB", 0)
	v.SetDefault("JWT_ACCESS_TTL_MINUTES", 15)
	v.SetDefault("JWT_REFRESH_TTL_DAYS", 30)
	v.SetDefault("S3_USE_SSL", false)
	v.SetDefault("S3_REGION", "us-east-1")
	v.SetDefault("SMS_PROVIDER", "mock")
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("LOG_FORMAT", "text")
	v.SetDefault("OPENAI_MODEL", "gpt-4o-mini")
	v.SetDefault("OPENAI_EMBEDDING_MODEL", "text-embedding-3-small")
	v.SetDefault("AI_MONTHLY_TOKENS_MAX", 500000)
	v.SetDefault("AI_MAX_DOC_SIZE_BYTES", 10485760) // 10 MB
	v.SetDefault("AI_CHUNK_SIZE", 400)              // words
	v.SetDefault("AI_CHUNK_OVERLAP", 50)            // words
	v.SetDefault("AI_QUIZ_MONTHLY_LIMIT", 20)       // бесплатно: 20 тестов от ИИ в месяц
	v.SetDefault("AI_WORD_MONTHLY_LIMIT", 300)      // переводов слов в месяц на ученика
	v.SetDefault("APP_MIN_VERSION", "0.0.0")

	// .env не обязателен — переменные окружения тоже работают
	if err := v.ReadInConfig(); err != nil {
		if !errors.As(err, &viper.ConfigFileNotFoundError{}) {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	cfg := &Config{
		Server: ServerConfig{
			Port:           v.GetString("SERVER_PORT"),
			Env:            v.GetString("SERVER_ENV"),
			Version:        v.GetString("SERVER_VERSION"),
			AllowedOrigins: v.GetStringSlice("SERVER_ALLOWED_ORIGINS"),
		},
		Database: DatabaseConfig{
			URL:      v.GetString("DATABASE_URL"),
			MaxConns: v.GetInt("DATABASE_MAX_CONNS"),
		},
		Redis: RedisConfig{
			Addr:     v.GetString("REDIS_ADDR"),
			Password: v.GetString("REDIS_PASSWORD"),
			DB:       v.GetInt("REDIS_DB"),
		},
		JWT: JWTConfig{
			AccessSecret:  v.GetString("JWT_ACCESS_SECRET"),
			RefreshSecret: v.GetString("JWT_REFRESH_SECRET"),
			AccessTTL:     time.Duration(v.GetInt("JWT_ACCESS_TTL_MINUTES")) * time.Minute,
			RefreshTTL:    time.Duration(v.GetInt("JWT_REFRESH_TTL_DAYS")) * 24 * time.Hour,
		},
		S3: S3Config{
			Endpoint:       v.GetString("S3_ENDPOINT"),
			PublicEndpoint: v.GetString("S3_PUBLIC_ENDPOINT"),
			PublicUseSSL:   v.GetBool("S3_PUBLIC_USE_SSL"),
			AccessKey:      v.GetString("S3_ACCESS_KEY"),
			SecretKey:      v.GetString("S3_SECRET_KEY"),
			Bucket:         v.GetString("S3_BUCKET"),
			UseSSL:         v.GetBool("S3_USE_SSL"),
			Region:         v.GetString("S3_REGION"),
		},
		SMS: SMSConfig{
			Provider:      v.GetString("SMS_PROVIDER"),
			DevCode:       v.GetString("SMS_DEV_CODE"),
			TestAccounts:  parseTestAccounts(v.GetString("AUTH_TEST_ACCOUNTS")),
			EskizEmail:    v.GetString("SMS_ESKIZ_EMAIL"),
			EskizPassword: v.GetString("SMS_ESKIZ_PASSWORD"),
			EskizFrom:     v.GetString("SMS_ESKIZ_FROM"),
		},
		FCM: FCMConfig{
			CredentialsPath: v.GetString("FCM_CREDENTIALS_PATH"),
			ProjectID:       v.GetString("FCM_PROJECT_ID"),
		},
		Sentry: SentryConfig{
			DSN: v.GetString("SENTRY_DSN"),
		},
		Log: LogConfig{
			Level:  v.GetString("LOG_LEVEL"),
			Format: v.GetString("LOG_FORMAT"),
		},
		AI: AIConfig{
			OpenAI: OpenAIConfig{
				APIKey:           v.GetString("OPENAI_API_KEY"),
				Model:            v.GetString("OPENAI_MODEL"),
				EmbeddingModel:   v.GetString("OPENAI_EMBEDDING_MODEL"),
				MonthlyTokensMax: v.GetInt("AI_MONTHLY_TOKENS_MAX"),
			},
			MaxDocSizeBytes:  v.GetInt64("AI_MAX_DOC_SIZE_BYTES"),
			ChunkSize:        v.GetInt("AI_CHUNK_SIZE"),
			ChunkOverlap:     v.GetInt("AI_CHUNK_OVERLAP"),
			QuizMonthlyLimit: v.GetInt("AI_QUIZ_MONTHLY_LIMIT"),
			WordMonthlyLimit: v.GetInt("AI_WORD_MONTHLY_LIMIT"),
		},
		App: AppConfig{
			MinVersion:   v.GetString("APP_MIN_VERSION"),
			Features:     splitList(v.GetString("APP_FEATURES")),
			CommunityURL: v.GetString("APP_COMMUNITY_URL"),
		},
		Google: GoogleConfig{
			ClientID: v.GetString("GOOGLE_CLIENT_ID"),
		},
		Telegram: TelegramConfig{
			BotToken:      v.GetString("TELEGRAM_BOT_TOKEN"),
			BotUsername:   v.GetString("TELEGRAM_BOT_USERNAME"),
			WebhookURL:    v.GetString("TELEGRAM_WEBHOOK_URL"),
			WebhookSecret: v.GetString("TELEGRAM_WEBHOOK_SECRET"),
			AdminChatIDs:  parseChatIDs(v.GetString("TELEGRAM_ADMIN_CHAT_IDS")),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return cfg, nil
}

var semverRe = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// splitList разбирает "a, b,,c" в [a b c].
func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func (c *Config) validate() error {
	if c.Database.URL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if c.Redis.Addr == "" {
		return fmt.Errorf("REDIS_ADDR is required")
	}
	if c.JWT.AccessSecret == "" || len(c.JWT.AccessSecret) < 32 {
		return fmt.Errorf("JWT_ACCESS_SECRET must be at least 32 chars")
	}
	if c.JWT.RefreshSecret == "" || len(c.JWT.RefreshSecret) < 32 {
		return fmt.Errorf("JWT_REFRESH_SECRET must be at least 32 chars")
	}
	if u := c.App.CommunityURL; u != "" && !strings.HasPrefix(u, "https://") {
		return fmt.Errorf("APP_COMMUNITY_URL must start with https://, got %q", u)
	}
	if !semverRe.MatchString(c.App.MinVersion) {
		return fmt.Errorf("APP_MIN_VERSION must look like 1.2.3, got %q", c.App.MinVersion)
	}
	// Фиксированный код позволяет войти в любой аккаунт — только для разработки.
	if c.SMS.DevCode != "" && (c.Server.IsProduction() || c.SMS.Provider != "mock") {
		return fmt.Errorf("SMS_DEV_CODE is allowed only with SMS_PROVIDER=mock outside production")
	}
	return nil
}

// parseChatIDs разбирает «123,-456» в список; нечисловые части пропускает.
func parseChatIDs(s string) []int64 {
	var out []int64
	for _, part := range strings.Split(s, ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil {
			out = append(out, id)
		}
	}
	return out
}

// parseTestAccounts разбирает «телефон=код,…»; код — ровно 6 цифр, иначе пара
// пропускается (лучше не завести тестовый номер, чем завести со слабым кодом).
func parseTestAccounts(s string) map[string]string {
	out := map[string]string{}
	for _, pair := range strings.Split(s, ",") {
		phone, code, ok := strings.Cut(strings.TrimSpace(pair), "=")
		if !ok || !strings.HasPrefix(phone, "+") || len(code) != 6 {
			continue
		}
		if _, err := strconv.Atoi(code); err != nil {
			continue
		}
		out[phone] = code
	}
	return out
}
