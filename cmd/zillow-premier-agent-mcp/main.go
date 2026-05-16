// Command zillow-premier-agent-mcp is a stdio MCP server.
//
// Config: ~/.zillow-premier-agent-mcp/config.json
//
//	{
//	  "cookie_header": "paste from browser DevTools → Network on premieragent.zillow.com → Request Headers → cookie",
//	  "user_agent":    "paste the same browser's User-Agent string"
//	}
//
// Env override: ZILLOW_PREMIER_AGENT_COOKIE_HEADER,
// ZILLOW_PREMIER_AGENT_USER_AGENT.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	zpa "github.com/teslashibe/zillow-premier-agent-go"
	zpamcp "github.com/teslashibe/zillow-premier-agent-go/mcp"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type configFile struct {
	CookieHeader string `json:"cookie_header"`
	UserAgent    string `json:"user_agent,omitempty"`
}

func defaultConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".zillow-premier-agent-mcp", "config.json")
}

func loadAuth() (zpa.Auth, error) {
	var cfg configFile
	data, err := os.ReadFile(defaultConfigPath())
	if err != nil && !os.IsNotExist(err) {
		return zpa.Auth{}, fmt.Errorf("read config: %w", err)
	}
	if data != nil {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return zpa.Auth{}, fmt.Errorf("parse config: %w", err)
		}
	}
	if v := os.Getenv("ZILLOW_PREMIER_AGENT_COOKIE_HEADER"); v != "" {
		cfg.CookieHeader = v
	}
	if v := os.Getenv("ZILLOW_PREMIER_AGENT_USER_AGENT"); v != "" {
		cfg.UserAgent = v
	}
	if cfg.CookieHeader == "" {
		return zpa.Auth{}, fmt.Errorf(
			"zillow-premier-agent CookieHeader not set. Paste your browser cookie into %s "+
				"as 'cookie_header'. PerimeterX blocks all programmatic requests without it.",
			defaultConfigPath())
	}
	return zpa.Auth{
		CookieHeader: cfg.CookieHeader,
		UserAgent:    cfg.UserAgent,
	}, nil
}

func main() {
	log.SetOutput(os.Stderr)
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "zillow-premier-agent-mcp:", err)
		os.Exit(1)
	}
}

func run() error {
	auth, err := loadAuth()
	if err != nil {
		return err
	}
	client, err := zpa.New(auth)
	if err != nil {
		return fmt.Errorf("init client: %w", err)
	}
	s := server.NewMCPServer("zillow-premier-agent-mcp", "0.1.0", server.WithToolCapabilities(true))
	for _, t := range (zpamcp.Provider{}).Tools() {
		t := t
		rawSchema, err := json.Marshal(t.InputSchema)
		if err != nil {
			return fmt.Errorf("marshal schema for %s: %w", t.Name, err)
		}
		tool := mcp.NewToolWithRawSchema(t.Name, t.Description, rawSchema)
		s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			raw, err := json.Marshal(req.Params.Arguments)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			result, invokeErr := t.Invoke(ctx, client, raw)
			if invokeErr != nil {
				return mcp.NewToolResultError(invokeErr.Error()), nil
			}
			out, err := json.Marshal(result)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			return mcp.NewToolResultText(string(out)), nil
		})
	}
	return server.ServeStdio(s)
}
