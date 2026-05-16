// Command zillow-premier-agent-login-probe validates the pasted
// browser cookie by calling the authenticated users/get JSON API
// and printing the parsed user envelope.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	zpa "github.com/teslashibe/zillow-premier-agent-go"
)

type configFile struct {
	CookieHeader string `json:"cookie_header"`
	UserAgent    string `json:"user_agent,omitempty"`
}

func main() {
	// Load from ~/.zillow-premier-agent-mcp/config.json if present, else env.
	var cfg configFile
	home, _ := os.UserHomeDir()
	if data, err := os.ReadFile(filepath.Join(home, ".zillow-premier-agent-mcp", "config.json")); err == nil {
		_ = json.Unmarshal(data, &cfg)
	}
	if v := os.Getenv("ZILLOW_PREMIER_AGENT_COOKIE_HEADER"); v != "" {
		cfg.CookieHeader = v
	}
	if v := os.Getenv("ZILLOW_PREMIER_AGENT_USER_AGENT"); v != "" {
		cfg.UserAgent = v
	}

	c, err := zpa.New(zpa.Auth{
		CookieHeader: cfg.CookieHeader,
		UserAgent:    cfg.UserAgent,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "init:", err)
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Required:")
		fmt.Fprintln(os.Stderr, "  Either fill ~/.zillow-premier-agent-mcp/config.json with cookie_header + user_agent,")
		fmt.Fprintln(os.Stderr, "  or set ZILLOW_PREMIER_AGENT_COOKIE_HEADER and ZILLOW_PREMIER_AGENT_USER_AGENT.")
		os.Exit(1)
	}
	user, err := c.Login(context.Background())
	if err != nil {
		if errors.Is(err, zpa.ErrBotChallenge) {
			fmt.Fprintln(os.Stderr, "PerimeterX challenge — refresh _px3/_pxhd/_pxvid cookies from a real browser session.")
		}
		fmt.Fprintln(os.Stderr, "login:", err)
		os.Exit(1)
	}
	fmt.Printf("logged in as %s (userToken=%s)\n", user.Email, user.UserToken)
	fmt.Printf("  email_verified=%v  id_verified=%v  payments_allowed=%v\n",
		user.IsEmailVerified, user.IsIdVerified, user.PaymentsAccessAllowed)
	fmt.Printf("  can_access: analytics=%v  contacts=%v  billing=%v  user_mgmt=%v\n",
		user.CanAccessAnalytics, user.CanAccessContacts, user.CanAccessBilling, user.CanAccessUserManagement)
	fmt.Printf("  flags: multifamily=%v  rocketship=%v  leasing_beta=%v  housing_connector=%v\n",
		user.IsMultifamilyCustomer, user.IsRocketshipCustomer, user.IsLeasingBeta, user.IsHousingConnector)
}
