// Package zillowpremieragent is a Go client + MCP tool surface for
// premieragent.zillow.com (Zillow Premier Agent). There is no public
// end-user API on this site (Zillow has a separate partner program
// requiring approval; this client is NOT that).
//
// # Bot protection
//
// premieragent.zillow.com is fronted by PerimeterX (now "HUMAN
// Security"). Plain server-side requests return HTTP 403 with
// `x-px-blocked: 1` and a captcha page body identifying as
// PerimeterX. The PX challenge cookies (_px3, _pxhd, _pxvid) cannot
// be produced from a non-browser caller. The only practical auth
// path is to paste an entire browser Cookie header (including PX
// cookies AND Zillow auth cookies — `zguid`, `loginmemento`,
// `JSESSIONID`, `_csrf`).
//
// # Operational note
//
// Zillow's ToS prohibit automated access. This client is intended
// strictly for the authenticated user's own dashboard data, rate-
// limited, and read-only.
package zillowpremieragent

import (
	"net/http"
	"net/http/cookiejar"
	"sync"
	"time"
)

const (
	// baseURL is the canonical host for authenticated Zillow Premier
	// Agent + Rental Manager dashboards. The legacy
	// premieragent.zillow.com host 301s/404s most paths; the actual
	// SPA + JSON proxy live under www.zillow.com.
	baseURL = "https://www.zillow.com"

	// apiPrefix is the Rental Manager proxy path that fronts the
	// authenticated JSON API. Every Premier Agent / Rental Manager
	// JSON endpoint we have reverse-engineered lives under this
	// prefix, e.g. /api/v1/users/get.
	apiPrefix = "/rental-manager/proxy/rental-manager-api"

	defaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.4 Safari/605.1.15"
	defaultRetries   = 2
	defaultRetryBase = 750 * time.Millisecond
	defaultMinGap    = 1500 * time.Millisecond
)

// Client talks to premieragent.zillow.com via pasted browser cookies.
type Client struct {
	auth       Auth
	httpClient *http.Client
	userAgent  string
	maxRetries int
	retryBase  time.Duration
	minGap     time.Duration

	gapMu     sync.Mutex
	lastReqAt time.Time

	authMu sync.RWMutex
}

// Option configures a Client.
type Option func(*Client)

// WithUserAgent overrides the default browser User-Agent. Should match
// the browser session you copied PX cookies from.
func WithUserAgent(ua string) Option { return func(c *Client) { c.userAgent = ua } }

// WithRetry sets retry policy.
func WithRetry(maxRetries int, base time.Duration) Option {
	return func(c *Client) {
		c.maxRetries = maxRetries
		c.retryBase = base
	}
}

// WithHTTPClient overrides the default http.Client. Nil is ignored.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithMinRequestGap sets the minimum gap between consecutive requests.
// Defaults to a conservative 1500ms for PerimeterX.
func WithMinRequestGap(d time.Duration) Option {
	return func(c *Client) { c.minGap = d }
}

// New constructs a Client. Auth.CookieHeader is required.
func New(auth Auth, opts ...Option) (*Client, error) {
	if auth.CookieHeader == "" {
		return nil, ErrInvalidAuth
	}
	jar, _ := cookiejar.New(nil)
	c := &Client{
		auth:       auth,
		httpClient: &http.Client{Timeout: 30 * time.Second, Jar: jar},
		userAgent:  defaultUserAgent,
		maxRetries: defaultRetries,
		retryBase:  defaultRetryBase,
		minGap:     defaultMinGap,
	}
	for _, o := range opts {
		o(c)
	}
	return c, nil
}

// AuthSnapshot returns the cached auth credentials.
func (c *Client) AuthSnapshot() Auth {
	c.authMu.RLock()
	defer c.authMu.RUnlock()
	return c.auth
}
