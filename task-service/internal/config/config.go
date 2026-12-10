package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPPort, GRPCPort, MongoURI, MongoDatabase, JWTIssuer, JWTActiveKeyID string
	NATSURL, NATSStream                                                    string
	InternalServiceToken                                                   string
	JWTKeys                                                                map[string]string
	ShutdownTimeout, DependencyTimeout                                     time.Duration
	OutboxPollInterval, OutboxPublishTimeout, OutboxDatabaseTimeout        time.Duration
	OutboxLeaseDuration, OutboxBaseRetryDelay, OutboxMaxRetryDelay         time.Duration
	OutboxPublishedRetention                                               time.Duration
	ConcurrencyLimit                                                       int
	OutboxEnabled                                                          bool
	OutboxWorkers, OutboxMaxAttempts                                       int
}

func Load() (*Config, error) {
	shutdown, e := duration("SHUTDOWN_TIMEOUT", 10*time.Second)
	if e != nil {
		return nil, e
	}
	dependency, e := duration("DEPENDENCY_TIMEOUT", 2*time.Second)
	if e != nil {
		return nil, e
	}
	limit, e := strconv.Atoi(env("SERVICE_CONCURRENCY_LIMIT", "200"))
	if e != nil || limit < 1 {
		return nil, fmt.Errorf("SERVICE_CONCURRENCY_LIMIT must be positive")
	}
	outboxEnabled, e := strconv.ParseBool(env("OUTBOX_ENABLED", "true"))
	if e != nil {
		return nil, fmt.Errorf("OUTBOX_ENABLED must be boolean")
	}
	outboxWorkers, e := positiveInt("OUTBOX_WORKERS", 2)
	if e != nil {
		return nil, e
	}
	outboxMaxAttempts, e := positiveInt("OUTBOX_MAX_ATTEMPTS", 20)
	if e != nil {
		return nil, e
	}
	poll, e := duration("OUTBOX_POLL_INTERVAL", time.Second)
	if e != nil {
		return nil, e
	}
	publishTimeout, e := duration("OUTBOX_PUBLISH_TIMEOUT", 5*time.Second)
	if e != nil {
		return nil, e
	}
	databaseTimeout, e := duration("OUTBOX_DATABASE_TIMEOUT", 3*time.Second)
	if e != nil {
		return nil, e
	}
	lease, e := duration("OUTBOX_LEASE_DURATION", 30*time.Second)
	if e != nil {
		return nil, e
	}
	baseRetry, e := duration("OUTBOX_BASE_RETRY_DELAY", 2*time.Second)
	if e != nil {
		return nil, e
	}
	maxRetry, e := duration("OUTBOX_MAX_RETRY_DELAY", 5*time.Minute)
	if e != nil {
		return nil, e
	}
	retention, e := duration("OUTBOX_PUBLISHED_RETENTION", 720*time.Hour)
	if e != nil {
		return nil, e
	}
	active := env("JWT_ACTIVE_KEY_ID", "current")
	keys := parseKeys(os.Getenv("JWT_KEYS"))
	if secret := os.Getenv("JWT_SECRET"); secret != "" {
		keys[active] = secret
	}
	c := &Config{HTTPPort: env("HTTP_PORT", "8081"), GRPCPort: env("GRPC_PORT", "50052"), MongoURI: os.Getenv("MONGO_URI"), MongoDatabase: env("MONGO_DATABASE", "tasks"), JWTIssuer: env("JWT_ISSUER", "user-service"), JWTActiveKeyID: active, JWTKeys: keys, ShutdownTimeout: shutdown, DependencyTimeout: dependency, ConcurrencyLimit: limit,
		NATSURL: env("NATS_URL", "nats://localhost:4222"), NATSStream: env("NATS_STREAM", "DOMAIN_EVENTS"), InternalServiceToken: env("INTERNAL_SERVICE_TOKEN", "local-notification-service-token-change-me"), OutboxEnabled: outboxEnabled, OutboxWorkers: outboxWorkers, OutboxMaxAttempts: outboxMaxAttempts,
		OutboxPollInterval: poll, OutboxPublishTimeout: publishTimeout, OutboxDatabaseTimeout: databaseTimeout, OutboxLeaseDuration: lease, OutboxBaseRetryDelay: baseRetry, OutboxMaxRetryDelay: maxRetry, OutboxPublishedRetention: retention}
	if c.MongoURI == "" || len(c.JWTKeys) == 0 {
		return nil, fmt.Errorf("MONGO_URI and JWT_SECRET or JWT_KEYS are required")
	}
	return c, nil
}

func positiveInt(key string, fallback int) (int, error) {
	value, err := strconv.Atoi(env(key, strconv.Itoa(fallback)))
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be positive", key)
	}
	return value, nil
}
func env(k, d string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return d
}
func duration(k string, d time.Duration) (time.Duration, error) {
	v := env(k, d.String())
	parsed, e := time.ParseDuration(v)
	if e != nil || parsed <= 0 {
		return 0, fmt.Errorf("invalid %s", k)
	}
	return parsed, nil
}
func parseKeys(v string) map[string]string {
	out := map[string]string{}
	for _, item := range strings.Split(v, ",") {
		p := strings.SplitN(item, ":", 2)
		if len(p) == 2 && strings.TrimSpace(p[0]) != "" && strings.TrimSpace(p[1]) != "" {
			out[strings.TrimSpace(p[0])] = strings.TrimSpace(p[1])
		}
	}
	return out
}
