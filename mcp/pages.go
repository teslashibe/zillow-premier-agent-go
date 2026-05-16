package mcp

import (
	"context"

	zpa "github.com/teslashibe/zillow-premier-agent-go"
	"github.com/teslashibe/mcptool"
)

// GetPathInput is the typed input for zillow_premier_agent_get_path.
type GetPathInput struct {
	Path string `json:"path" jsonschema:"description=Path under premieragent.zillow.com (e.g. /inbox /contacts /listings /reports /my-account/profile),required"`
}

func getPath(ctx context.Context, c *zpa.Client, in GetPathInput) (any, error) {
	return c.GetPath(ctx, in.Path)
}

var pageTools = []mcptool.Tool{
	mcptool.Define[*zpa.Client, GetPathInput](
		"zillow_premier_agent_get_path",
		"Fetch raw HTML for an authenticated path under premieragent.zillow.com. Read-only; your-account dashboards only.",
		"GetPath",
		getPath,
	),
}
