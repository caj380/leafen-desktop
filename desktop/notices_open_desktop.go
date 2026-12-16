//go:build (darwin && !ios) || windows

package main

import (
	"encoding/json"
	"net/url"
	"strings"
)

// openNoticePage opens the page of a notice the person pressed in the menu
// bar or the tray in a new tab of the window in front, shown, signed in as
// the notice's account (user) on its server (profile) as a tab keeps its
// sign-in (window_tabs_kept.go): the window brought forward on it. address
// is the page on that server; only its path, search and hash are taken, so
// the tab stays on the app's own pages.
func openNoticePage(profile, user, address string) {
	parsed, err := url.Parse(address)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return
	}
	path := parsed.RequestURI()
	if parsed.Fragment != "" {
		path += "#" + parsed.EscapedFragment()
	}
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.HasPrefix(path, `/\`) {
		return
	}
	signIn := ""
	if profile != "" {
		if said, err := json.Marshal(struct {
			Profile string `json:"profile"`
			User    string `json:"user"`
		}{profile, user}); err == nil && len(said) <= maxSignIn {
			signIn = string(said)
		}
	}
	openTabInSignIn(path, signIn)
}
