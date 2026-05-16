# zillow-premier-agent-go

Private Go client + MCP server for the authenticated Zillow Premier
Agent / Rental Manager dashboards. There is no public end-user API
(Zillow has a separate partner program requiring approval; this client
is NOT that).

## Auth model

The dashboards live under **`www.zillow.com`** (the
`premieragent.zillow.com` host 301s/404s most paths). The SPA hits a
JSON proxy under `www.zillow.com/rental-manager/proxy/*`.

`www.zillow.com` is fronted by **PerimeterX** (now "HUMAN Security").
The PX challenge cookies (`_px3`, `_pxhd`, `_pxvid`) cannot be
produced by a non-browser caller, so programmatic email/password
login is not available. **Only working auth path:** paste your
browser cookie set.

### How to capture (one-time, per browser session)

1. Log in at https://www.zillow.com/premier-agent/ in Safari/Chrome.
2. DevTools → Network → click any request to `www.zillow.com` → Headers
   → Request Headers → copy the entire `cookie:` value.
3. Drop it into `~/.zillow-premier-agent-mcp/config.json`:

```json
{
  "cookie_header": "optimizelyEndUserId=…; pa_access_token=…; loginmemento=…; userid=…; ZILLOW_SID=…; ZILLOW_SSID=…; mfa=…; _px3=…; _pxvid=…; zguid=…; …",
  "user_agent":    "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.4 Safari/605.1.15"
}
```

**`user_agent` MUST match the browser the cookie was captured from** —
PerimeterX fingerprints UA + cookie together and will rotate `_px3`
out from under you if they disagree.

PX cookies typically remain valid for a few hours.

## Quick start (library)

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    zpa "github.com/teslashibe/zillow-premier-agent-go"
)

func main() {
    c, err := zpa.New(zpa.Auth{
        CookieHeader: os.Getenv("ZILLOW_PREMIER_AGENT_COOKIE_HEADER"),
        UserAgent:    os.Getenv("ZILLOW_PREMIER_AGENT_USER_AGENT"),
    })
    if err != nil { log.Fatal(err) }

    me, err := c.Login(context.Background())
    if err != nil { log.Fatal(err) }
    fmt.Printf("logged in as %s (userToken=%s)\n", me.Email, me.UserToken)
}
```

## Supported operations (v0.2)

| Area  | Methods                                  |
|-------|------------------------------------------|
| Auth  | `Login`, `GetMe`, `AuthSnapshot`         |
| JSON  | `GetAPI` (rental-manager proxy reader)   |
| HTML  | `GetPath` (dashboard page reader)        |

### Known authenticated JSON endpoints (GET)

- `/rental-manager/proxy/rental-manager-api/api/v1/users/get` ✓
  (verified — returns email, userToken, permission flags)

More are added here as they're identified via DevTools → Network →
XHR while clicking through the dashboards. The PRs that add typed
wrappers should also bump this list.

### Known authenticated HTML pages

- `/premier-agent/` — Premier Agent landing
- `/rental-manager` — Rental Manager landing
- `/rental-manager/properties` — properties dashboard
- `/rental-manager/listings` — listings dashboard
- `/myzillow/account` — Zillow account

## TODO

- [ ] Identify the JSON XHRs fired by /rental-manager/properties and
      /rental-manager/listings; add typed wrappers
      (`ListProperties`, `ListListings`, `GetListing(id)`).
- [ ] Premier Agent inbox/contacts JSON endpoints — likely also under
      `/rental-manager/proxy/*` or a sibling proxy.
- [ ] Cookie-freshness probe that classifies failures: PX expired vs
      Zillow session expired vs IP change.

## Operational caveat

Zillow's ToS prohibit automated access. This client is intentionally
**read-only**, **rate-limited** (1 req / 1.5s default), and scoped to
your own dashboards. Do not parallelize, raise the rate, or use against
accounts you don't own.

## MCP server

```bash
go install github.com/teslashibe/zillow-premier-agent-go/cmd/zillow-premier-agent-mcp@latest
```

Register with Cursor:

```json
{
  "mcpServers": {
    "zillow_premier_agent": { "command": "/Users/you/go/bin/zillow-premier-agent-mcp" }
  }
}
```

## License

Private. Internal use only.
