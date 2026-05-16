package zillowpremieragent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// Login validates the pasted CookieHeader by calling GetMe. There is
// no programmatic email/password path — PerimeterX challenge cookies
// cannot be produced from a non-browser caller.
func (c *Client) Login(ctx context.Context) (*User, error) {
	return c.GetMe(ctx)
}

// GetMe calls the authenticated JSON endpoint
//
//	GET /rental-manager/proxy/rental-manager-api/api/v1/users/get
//	    ?pageWithSensitiveInformation=false&includeSummary=false
//
// and returns the typed User envelope (email, userToken, permission
// flags). This is the cleanest "am I logged in?" probe — it returns
// 200 with loggedIn:true when cookies are good, or 401/403 when the
// PerimeterX or auth cookies have expired.
func (c *Client) GetMe(ctx context.Context) (*User, error) {
	const path = apiPrefix + "/api/v1/users/get?pageWithSensitiveInformation=false&includeSummary=false"

	raw, _, err := c.getJSON(ctx, path)
	if err != nil {
		if errors.Is(err, ErrBotChallenge) {
			return nil, fmt.Errorf("GetMe: %w", err)
		}
		return nil, fmt.Errorf("GetMe: %w", err)
	}

	var env UsersGetResponse
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("%w: malformed users/get response: %v", ErrRequestFailed, err)
	}
	if !env.Response.LoggedIn {
		return &env.Response, fmt.Errorf("%w: users/get returned loggedIn=false", ErrUnauthorized)
	}
	return &env.Response, nil
}
