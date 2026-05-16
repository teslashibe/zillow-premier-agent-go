package zillowpremieragent

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
)

var titleRe = regexp.MustCompile(`(?is)<title>\s*(.*?)\s*</title>`)

// GetAPI issues an authenticated GET against a JSON path under
// www.zillow.com (typically /rental-manager/proxy/rental-manager-api/...)
// and returns a parsed APIResult.
//
// If the body parses as JSON, APIResult.Data is the decoded value;
// otherwise APIResult.Raw carries the raw response body.
//
// Useful endpoints to start with (all GET):
//
//   - /rental-manager/proxy/rental-manager-api/api/v1/users/get
//       ?pageWithSensitiveInformation=false&includeSummary=false
//
// More endpoints will be added here as we identify them by watching
// DevTools → Network → XHR while clicking through the
// /rental-manager and /premier-agent dashboards in a logged-in
// browser session.
func (c *Client) GetAPI(ctx context.Context, path string) (*APIResult, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	raw, status, err := c.getJSON(ctx, path)
	if err != nil {
		return nil, err
	}
	res := &APIResult{Path: path, StatusCode: status}
	var parsed any
	if json.Unmarshal(raw, &parsed) == nil {
		res.Data = parsed
	} else {
		res.Raw = string(raw)
	}
	return res, nil
}

// GetPath fetches an arbitrary authenticated HTML page under
// www.zillow.com and returns raw HTML + title.
//
// Useful paths (READ-ONLY, your-account-only):
//
//   - /premier-agent/                — Premier Agent landing
//   - /rental-manager                — Rental Manager landing
//   - /rental-manager/properties     — properties dashboard
//   - /rental-manager/listings       — listings dashboard
//   - /myzillow/account              — Zillow account page
//
// PerimeterX rate-limits aggressively; do not parallelize.
func (c *Client) GetPath(ctx context.Context, path string) (*PageResult, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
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
