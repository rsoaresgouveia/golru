package golru

import "time"

// config holds the settings a Cache is built with. Options populate it inside
// New and it is then copied onto the Cache, which keeps Options non-generic.
type config struct {
	ttl   time.Duration
	clock func() time.Time
}

// Option customizes a Cache at construction time.
type Option func(*config)

// WithTTL makes entries expire after d. Entries written with a positive TTL are
// dropped lazily on the first Get (or reported absent by Contains) once they are
// observed past expiry. A non-positive d disables expiry, which is the default.
func WithTTL(d time.Duration) Option {
	return func(c *config) { c.ttl = d }
}

// WithClock injects the time source used for TTL bookkeeping. It defaults to
// time.Now; tests pass a controllable clock to drive expiry deterministically
// without real sleeping. A nil clock is ignored.
func WithClock(clock func() time.Time) Option {
	return func(c *config) {
		if clock != nil {
			c.clock = clock
		}
	}
}
