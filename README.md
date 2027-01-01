<picture><source media="(max-width: 680px)" srcset="assets/cover-mobile.svg"><img src="assets/cover.svg" alt="SSB AntiFlood — Rate limits for group chats" width="100%"></picture>

# SSB AntiFlood

Give each member an independent message limit in each room. Get the remaining wait time when a window fills.

**Go 1.22+** · Standard library only · Runs offline

## Run locally

From the repository root, run the tests and example.

```sh
go test ./...
go vet ./...
go run ./example
```

## Example

```go
package main

import (
    "fmt"
    "time"
    flood "github.com/Skill-Aura-Official/ssb-antiflood"
)

func main() {
    limit, err := flood.New(1, time.Minute, 100)
    if err != nil { panic(err) }
    for i := 0; i < 2; i++ {
        wait, err := limit.Allow(-10, 7)
        if err != nil { panic(err) }
        fmt.Println(wait == 0) // true, then false
    }
}
```

Each window starts with the first accepted event. A full limiter returns `ErrCapacity` for an unseen pair if all slots are active. Check the error before checking the delay. Expired slots are reused in insertion order.

## Operational limits

One process, fixed windows. Two bursts can straddle a boundary. The caller supplies trusted room and user IDs, handles errors and decides whether to delay messages.

## First contribution

**Add a benchmark for new members arriving at capacity.** Compare existing and unseen pairs at two table sizes with a frozen clock. Report allocations and check that live entries survive.

[Contribution guide](CONTRIBUTING.md) · [Security reports](SECURITY.md)
