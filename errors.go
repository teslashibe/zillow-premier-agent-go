package zillowpremieragent

import (
	"errors"
	"fmt"
)

// Sentinel errors.
var (
	ErrInvalidAuth   = errors.New("zillowpremieragent: missing or invalid auth credentials (paste browser CookieHeader)")
	ErrUnauthorized  = errors.New("zillowpremieragent: unauthorized (session expired — re-paste cookies)")
	ErrForbidden     = errors.New("zillowpremieragent: forbidden")
	ErrNotFound      = errors.New("zillowpremieragent: not found")
	ErrRateLimited   = errors.New("zillowpremieragent: rate limited")
	ErrInvalidParams = errors.New("zillowpremieragent: invalid parameters")
	ErrRequestFailed = errors.New("zillowpremieragent: request failed")
	ErrBotChallenge  = errors.New("zillowpremieragent: PerimeterX bot challenge — refresh _px3/_pxhd cookies from a real browser session")
)

// HTTPError is returned for unexpected non-2xx HTTP responses.
type HTTPError struct {
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("zillowpremieragent: HTTP %d: %s", e.StatusCode, e.Body)
}
