# cache

Simple generic in-memory cache implementation with optional TTL support.

## Usage

Create a cache without TTL:

```
import "github.com/plan42-ai/cache"

c := cache.NewCache[string, int]()
c.AddIfNotPresent("key", 1)
value, ok := c.GetCachedValue("key")
```

Create a cache with a default TTL that applies to every inserted item:

```
import (
	"time"

	"github.com/plan42-ai/cache"
)

c := cache.NewCacheWithTTL[string, int](5 * time.Second)
c.CreateIfNotPresent("key", func() int { return 42 })
```

Provide a custom TTL for a specific entry while keeping the existing API intact:

```
import (
	"time"

	"github.com/plan42-ai/cache"
)

c := cache.NewCache[string, int]()
c.AddIfNotPresentWithTTL("short", 1, 500*time.Millisecond)
c.CreateIfNotPresentWithTTL("shorter", 100*time.Millisecond, func() int { return 2 })
```

Call `Close()` when you are done with the cache to stop background timers.
