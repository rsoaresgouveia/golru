# Architecture

golru is a single, small package with two source files:

1. **lru.go** — `Cache[K, V]`, a fixed-capacity LRU cache backed by a Go map for
   O(1) lookup and a `container/list` doubly-linked list for O(1) recency
   updates and eviction. All operations take a single `sync.Mutex`, so the cache
   is safe for concurrent use.
2. **options.go** — functional options (`WithTTL`, `WithClock`) applied in `New`.
   The injectable clock keeps TTL behavior deterministic and fast to test.

Development follows GitFlow: `feature/*` -> `develop` -> `RC-<version>` -> `main`.
