// Command zillow-premier-agent-login-probe validates the pasted
// browser cookie by fetching /inbox.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	zpa "github.com/teslashibe/zillow-premier-agent-go"
)

func main() {
	auth := zpa.Auth{
		CookieHeader: os.Getenv("ZILLOW_PREMIER_AGENT_COOKIE_HEADER"),
		UserAgent:    os.Getenv("ZILLOW_PREMIER_AGENT_USER_AGENT"),
	}
	c, err := zpa.New(auth)
	if err != nil {
		fmt.Fprintln(os.Stderr, "init:", err)
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Required:")
		fmt.Fprintln(os.Stderr, "  ZILLOW_PREMIER_AGENT_COOKIE_HEADER='<paste entire cookie: header from")
		fmt.Fprintln(os.Stderr, "                                      DevTools→Network on premieragent.zillow.com>'")
		fmt.Fprintln(os.Stderr, "  ZILLOW_PREMIER_AGENT_USER_AGENT='<exact UA from same browser tab>'  (recommended)")
		os.Exit(1)
	}
	user, err := c.Login(context.Background())
	if err != nil {
		if errors.Is(err, zpa.ErrBotChallenge) {
			fmt.Fprintln(os.Stderr, "PerimeterX challenge — refresh _px3/_pxhd cookies from a real browser session.")
		}
		fmt.Fprintln(os.Stderr, "login:", err)
		os.Exit(1)
	}
	fmt.Printf("logged in (logged_in=%v) title=%q\n", user.LoggedIn, user.DisplayName)
}
