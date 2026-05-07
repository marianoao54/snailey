package notifications

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/marianop/snailey-walker-rewards/backend/internal/db"
	"github.com/rs/zerolog/log"
)

// SettingsCache provides in-memory caching of settings with a configurable TTL.
// The worker uses this to avoid reading settings from DB on every job.
type SettingsCache struct {
	values      map[string]string
	mu          sync.RWMutex
	lastRefresh time.Time
	ttl         time.Duration
	queries     *db.Queries
}

// NewSettingsCache creates a new cache with the given TTL.
func NewSettingsCache(queries *db.Queries, ttl time.Duration) *SettingsCache {
	return &SettingsCache{
		values:  make(map[string]string),
		ttl:     ttl,
		queries: queries,
	}
}

// Init performs the initial load of settings. Must be called at startup.
func (c *SettingsCache) Init(ctx context.Context) error {
	return c.refresh(ctx)
}

// Get returns a setting value. If the cache has expired, it triggers a background refresh.
func (c *SettingsCache) Get(ctx context.Context, key string) string {
	c.mu.RLock()
	expired := time.Since(c.lastRefresh) > c.ttl
	val := c.values[key]
	c.mu.RUnlock()

	if expired {
		// Refresh under write lock
		if err := c.refresh(ctx); err != nil {
			log.Warn().Err(err).Msg("settings cache refresh failed, using stale data")
		}
		c.mu.RLock()
		val = c.values[key]
		c.mu.RUnlock()
	}

	return val
}

// GetInt returns a setting as integer, with a fallback default.
func (c *SettingsCache) GetInt(ctx context.Context, key string, defaultVal int) int {
	raw := c.Get(ctx, key)
	if raw == "" {
		return defaultVal
	}
	// Settings are stored as JSONB, so values may be quoted strings or raw numbers
	// Strip quotes if present
	raw = stripJSONQuotes(raw)
	var n int
	if _, err := fmt.Sscanf(raw, "%d", &n); err != nil || n <= 0 {
		return defaultVal
	}
	return n
}

func stripJSONQuotes(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}

func (c *SettingsCache) refresh(ctx context.Context) error {
	settings, err := c.queries.GetAllSettings(ctx)
	if err != nil {
		return err
	}

	newMap := make(map[string]string, len(settings))
	for _, s := range settings {
		// value_json is JSONB — for simple string values it will be like `"hello"` (with quotes)
		// We store the raw JSON representation for Get(), and strip quotes in GetInt()
		newMap[s.Key] = string(s.ValueJson)
	}

	c.mu.Lock()
	c.values = newMap
	c.lastRefresh = time.Now()
	c.mu.Unlock()

	log.Debug().Int("count", len(newMap)).Msg("settings cache refreshed")
	return nil
}
