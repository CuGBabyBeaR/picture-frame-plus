package weather

import (
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"sync"

	"github.com/MateEke/picture-frame/internal/config"
)

// Deps are the process-wide dependencies handed to every provider factory, so
// adapters never build their own clients (one timeout policy, one connection pool).
type Deps struct {
	Log    *slog.Logger
	Client *http.Client
}

// Factory builds a Fetcher from the resolved [weather] config. Providers register
// themselves in init(), so adding one touches no control flow here.
type Factory func(cfg config.WeatherConfig, deps Deps) (Fetcher, error)

var (
	registryMu sync.RWMutex
	registry   = map[string]Factory{}
)

// Register makes a provider name available to Build. Registering the same name
// twice is a programming error and panics, like database/sql.Register.
func Register(name string, f Factory) {
	if name == "" {
		panic("weather: Register called with an empty provider name")
	}
	if f == nil {
		panic("weather: Register called with a nil factory for " + name)
	}
	registryMu.Lock()
	defer registryMu.Unlock()
	if _, dup := registry[name]; dup {
		panic("weather: Register called twice for provider " + name)
	}
	registry[name] = f
}

// Build constructs the provider named by cfg.Provider. It fails for an unknown
// name rather than silently falling back, so a typo surfaces in the startup log.
func Build(cfg config.WeatherConfig, deps Deps) (Fetcher, error) {
	registryMu.RLock()
	factory, ok := registry[cfg.Provider]
	registryMu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("unknown weather provider %q (registered: %v)", cfg.Provider, Names())
	}
	fetcher, err := factory(cfg, deps)
	if err != nil {
		return nil, fmt.Errorf("weather provider %q: %w", cfg.Provider, err)
	}
	return fetcher, nil
}

// Names returns the registered provider names, sorted for stable output in logs,
// error messages and the admin dropdown.
func Names() []string {
	registryMu.RLock()
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	registryMu.RUnlock()
	sort.Strings(names)
	return names
}
