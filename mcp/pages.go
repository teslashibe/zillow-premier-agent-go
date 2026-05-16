package mcp

import (
	"context"

	zpa "github.com/teslashibe/zillow-premier-agent-go"
	"github.com/teslashibe/mcptool"
)

// GetPathInput is the typed input for zillow_premier_agent_get_path.
type GetPathInput struct {
	Path string `json:"path" jsonschema:"description=Path under www.zillow.com HTML pages (e.g. /premier-agent/ /rental-manager /rental-manager/properties /rental-manager/listings /myzillow/account),required"`
}

func getPath(ctx context.Context, c *zpa.Client, in GetPathInput) (any, error) {
	return c.GetPath(ctx, in.Path)
}

// GetAPIInput is the typed input for zillow_premier_agent_get_api.
type GetAPIInput struct {
	Path string `json:"path" jsonschema:"description=JSON endpoint under www.zillow.com — typically /rental-manager/proxy/rental-manager-api/api/v1/... — see Zillow Premier Agent README for known endpoints,required"`
}

func getAPI(ctx context.Context, c *zpa.Client, in GetAPIInput) (any, error) {
	return c.GetAPI(ctx, in.Path)
}

var pageTools = []mcptool.Tool{
	mcptool.Define[*zpa.Client, GetPathInput](
		"zillow_premier_agent_get_path",
		"Fetch raw HTML for an authenticated page under www.zillow.com (Premier Agent / Rental Manager dashboards).",
		"GetPath",
		getPath,
	),
	mcptool.Define[*zpa.Client, GetAPIInput](
		"zillow_premier_agent_get_api",
		"GET an authenticated JSON endpoint under www.zillow.com (e.g. /rental-manager/proxy/rental-manager-api/api/v1/users/get). Returns parsed JSON when possible, raw body otherwise.",
		"GetAPI",
		getAPI,
	),
}
