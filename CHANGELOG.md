# Changelog

All notable changes to this project are documented here.

## [0.1.0] - 2020-06-28
### Added
- Generic, thread-safe `Cache[K, V]` with LRU eviction (map + linked list).
- `Get`, `Put`, `Remove`, `Len`, `Purge`.
- Optional per-entry TTL via `WithTTL`, with an injectable clock via `WithClock`.
