package zillowpremieragent

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Login validates the pasted CookieHeader by calling GetMe. There is no
// programmatic email/password path — PerimeterX challenge cookies
// cannot be produced from a non-browser caller.
func (c *Client) Login(ctx context.Context) (*User, error) {
	return c.GetMe(ctx)
}

var titleRe = regexp.MustCompile(`(?is)<title>\s*(.*?)\s*</title>`)

// GetMe fetches the Premier Agent inbox-style landing and looks for
// the authenticated dashboard chrome.
func (c *Client) GetMe(ctx context.Context) (*User, error) {
	body, _, err := c.getBytes(ctx, "/inbox", nil)
	if err != nil {
		if errors.Is(err, ErrBotChallenge) {
			return nil, fmt.Errorf("GetMe: %w", err)
		}
		return nil, fmt.Errorf("GetMe: %w", err)
	}
	html := strings.ToLower(string(body))
	loggedIn := strings.Contains(html, "sign out") ||
		strings.Contains(html, "log out") ||
		strings.Contains(html, "premier-agent") ||
		strings.Contains(html, "premieragent")

	u := &User{LoggedIn: loggedIn}
	if m := titleRe.FindStringSubmatch(string(body)); len(m) > 1 {
		u.DisplayName = strings.TrimSpace(m[1])
	}
	if !loggedIn {
		return u, fmt.Errorf("%w: dashboard does not look authenticated", ErrUnauthorized)
	}
	return u, nil
}
