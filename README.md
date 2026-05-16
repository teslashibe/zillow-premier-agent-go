# zillow-premier-agent-go

Private Go client + MCP server for
[premieragent.zillow.com](https://premieragent.zillow.com) (Zillow
Premier Agent dashboard). There is no public end-user API on this
site — Zillow has a separate **partner** program requiring approval;
this client is NOT that.

## Bot protection — read this first

premieragent.zillow.com is fronted by **PerimeterX** (now "HUMAN
Security"). Plain `curl` to `/` returns:

```
HTTP/2 403
x-px-blocked: 1
<title>Access to this page has been denied | PerimeterX</title>
```

The PX challenge cookies (`_px3`, `_pxhd`, `_pxvid`) cannot be
produced by a non-browser caller. **Only working auth path:** paste
your entire browser `cookie:` request header (PX cookies + Zillow
auth cookies like `zguid`, `loginmemento`, `JSESSIONID`, `_csrf`).

How to capture:

1. Log in at https://premieragent.zillow.com in Chrome.
2. DevTools → Network → click any request to
   `premieragent.zillow.com` → Headers → Request Headers → copy the
   entire `cookie:` value.
3. `export ZILLOW_PREMIER_AGENT_COOKIE_HEADER='<paste>'` and
   `ZILLOW_PREMIER_AGENT_USER_AGENT='<exact UA>'` (PerimeterX
   fingerprints UA + cookie together).

PX cookies typically remain valid for several hours.

## Operational caveat

Zillow's ToS prohibit automated access. This client is intentionally
read-only, rate-limited (1 req / 1.5s default), and scoped to your
own dashboards.

## Supported operations (v0.1)

| Area  | Methods                              |
|-------|--------------------------------------|
| Auth  | `Login`, `GetMe`, `AuthSnapshot`     |
| Pages | `GetPath`                            |

Useful `GetPath` values:

- `/inbox`
- `/contacts`
- `/listings`
- `/reports`
- `/market-reports`
- `/my-account`
- `/my-account/profile`
- `/my-account/team`

## TODO

- [ ] Typed wrappers for inbox / contacts / listings dashboards.
- [ ] Identify the JSON XHR endpoints fired by /inbox and /reports
      and add typed readers — far cleaner than HTML scrape.
- [ ] Cookie-freshness probe with clear error when `_px3` expires.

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
