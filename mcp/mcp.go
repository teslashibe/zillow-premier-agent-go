// Package mcp exposes zillow-premier-agent-go as a set of MCP tools.
package mcp

import "github.com/teslashibe/mcptool"

// Provider implements [mcptool.Provider] for zillow-premier-agent-go.
type Provider struct{}

// Platform returns "zillow_premier_agent".
func (Provider) Platform() string { return "zillow_premier_agent" }

// Tools returns every MCP tool, in registration order.
func (Provider) Tools() []mcptool.Tool {
	out := make([]mcptool.Tool, 0, len(authTools)+len(pageTools))
	out = append(out, authTools...)
	out = append(out, pageTools...)
	return out
}
