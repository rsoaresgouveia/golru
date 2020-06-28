# golru

> A thread-safe, generic LRU cache with optional TTL for Go.

[![CI](https://github.com/rsoaresgouveia/golru/actions/workflows/ci.yml/badge.svg)](https://github.com/rsoaresgouveia/golru/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
![Go](https://img.shields.io/badge/Go-00ADD8)

golru is a compact least-recently-used cache built on Go generics: a map for
O(1) lookups and a doubly-linked list for O(1) recency updates and eviction. It
is safe for concurrent use and supports an optional per-entry TTL. Standard
library only — no external dependencies.

## Features

- **Generic** — `Cache[K comparable, V any]`; no `interface{}`, no casts.
- **LRU eviction** — bounded to a fixed capacity; the least-recently-used entry
  is evicted on overflow.
- **Thread-safe** — every operation is guarded by a `sync.Mutex`.
- **Optional TTL** — `WithTTL` expires entries; expiry is checked lazily on read.
- **Injectable clock** — `WithClock` makes TTL behavior deterministic in tests.
- **Total constructor** — a capacity <= 0 yields a cache that stores nothing
  rather than panicking.

## Install

```bash
go get github.com/rsoaresgouveia/golru
```

## Usage

```go
package main

import (
	"fmt"
	"time"

	"github.com/rsoaresgouveia/golru"
)

func main() {
	// A cache of up to 2 entries whose values expire after a minute.
	c := golru.New[string, int](2, golru.WithTTL(time.Minute))

	c.Put("a", 1)
	c.Put("b", 2)

	if v, ok := c.Get("a"); ok {
		fmt.Println("a =", v)
	}

	c.Put("c", 3) // "b" is the least-recently-used entry and is evicted.
	fmt.Println("contains b:", c.Contains("b")) // false
	fmt.Println("keys:", c.Keys())              // most-recent first
}
```

## API

| Symbol | Description |
|--------|-------------|
| `New[K, V](capacity, opts...)` | Create a cache; options configure TTL/clock. |
| `Get(key) (V, bool)` | Fetch a live value and promote it to most-recent. |
| `Put(key, value)` | Insert/update a value; evicts LRU past capacity. |
| `Contains(key) bool` | Report presence of a live entry without touching recency. |
| `Remove(key) bool` | Delete an entry; reports whether it existed. |
| `Keys() []K` | Live keys, most- to least-recently-used. |
| `Len() int` | Number of stored entries. |
| `Purge()` | Drop every entry. |
| `WithTTL(d)` | Expire entries after `d`. |
| `WithClock(fn)` | Inject the time source used for TTL. |

## Testing

Tests must pass before every commit — see [CONTRIBUTING.md](CONTRIBUTING.md).

```bash
go test ./...
```

## License

MIT — see [LICENSE](LICENSE).
