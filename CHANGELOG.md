# Changelog

All notable changes to this project are documented here.

## [0.2.0] - 2020-12-14
### Added
- `Contains` — report a live entry without changing recency.
- `Keys` — list keys from most- to least-recently-used.
### Changed
- Route every deletion through a single `removeElement` helper.
### Fixed
- `Get` now honors TTL: expired entries are dropped lazily instead of being
  returned. Previously a value written with `WithTTL` stayed readable forever.

## [0.1.0] - 2020-06-28
### Added
- Generic, thread-safe `Cache[K, V]` with LRU eviction (map + linked list).
- `Get`, `Put`, `Remove`, `Len`, `Purge`.
- Optional per-entry TTL via `WithTTL`, with an injectable clock via `WithClock`.
