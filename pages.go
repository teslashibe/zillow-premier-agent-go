package zillowpremieragent

import (
	"context"
	"strings"
)

// GetPath fetches an arbitrary authenticated path under
// premieragent.zillow.com and returns raw HTML.
//
// Useful paths (READ-ONLY, your-account-only):
//
//   - /inbox                        — leads inbox / conversations
//   - /contacts                     — contact list
//   - /listings                     — your active listings
//   - /reports                      — performance reports
//   - /market-reports               — market activity
//   - /my-account                   — settings
//   - /my-account/profile           — agent profile
//   - /my-account/team              — team membership
//
// PerimeterX rate-limits aggressively; do not parallelize.
func (c *Client) GetPath(ctx context.Context, path string) (*PageResult, error) {
	body, status, err := c.getBytes(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	p := &PageResult{
		URL:          baseURL + path,
		StatusCode:   status,
		ContentBytes: len(body),
		HTML:         string(body),
	}
	if m := titleRe.FindStringSubmatch(p.HTML); len(m) > 1 {
		p.Title = strings.TrimSpace(m[1])
	}
	return p, nil
}
