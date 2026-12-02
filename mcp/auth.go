package mcp

import (
	"context"

	"github.com/teslashibe/mcptool"
	zpa "github.com/teslashibe/zillow-premier-agent-go"
)

// LoginInput is the typed input for zillow_premier_agent_login.
type LoginInput struct{}

func login(ctx context.Context, c *zpa.Client, _ LoginInput) (any, error) {
	return c.Login(ctx)
}

// GetMeInput is the typed input for zillow_premier_agent_get_me.
type GetMeInput struct{}

func getMe(ctx context.Context, c *zpa.Client, _ GetMeInput) (any, error) {
	return c.GetMe(ctx)
}

var authTools = []mcptool.Tool{
	mcptool.Define[*zpa.Client, LoginInput](
		"zillow_premier_agent_login",
		"Validate the pasted browser CookieHeader by fetching /inbox and confirming the dashboard renders.",
		"Login",
		login,
	),
	mcptool.Define[*zpa.Client, GetMeInput](
		"zillow_premier_agent_get_me",
		"Confirm the cached session is alive; returns dashboard title.",
		"GetMe",
		getMe,
	),
}
