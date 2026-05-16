package zillowpremieragent

// Auth carries the credentials needed to talk to
// premieragent.zillow.com. Programmatic email/password login is not
// supported (PerimeterX); use CookieHeader.
type Auth struct {
	Email        string
	Password     string
	CookieHeader string

	// UserAgent must match the User-Agent of the browser session the
	// CookieHeader was captured from. PerimeterX fingerprints UA +
	// cookie together. If empty, the client uses a recent Chrome UA.
	UserAgent string
}

// User is the minimal current-user stub. The PA dashboard has no
// JSON /me endpoint exposed publicly; we infer login from dashboard
// HTML.
type User struct {
	DisplayName string `json:"display_name,omitempty"`
	LoggedIn    bool   `json:"logged_in"`
}

// PageResult is the envelope returned by raw page fetches.
type PageResult struct {
	URL          string `json:"url"`
	StatusCode   int    `json:"status_code"`
	ContentBytes int    `json:"content_bytes"`
	Title        string `json:"title,omitempty"`
	HTML         string `json:"html,omitempty"`
}
