package main

import (
	"errors"
	"net/url"
	"strings"

	"leafen.org/leafen/internal/app"
)

// LocalBrowser opens the window's server in this computer's browser, as the
// app's start screen asks (web/src/lib/desktopBrowserOpen.ts): at the
// server's outside address when it has one, else where the window reaches
// it — this computer's own server or another one the app is signed in to —
// on the page of a one-time device code the window made there, which signs
// that browser in as a device of the window's account and goes on at the
// page asked for. The page carries the app's mark for this computer on
// that server (profile), as a notice's does (markedPage); in a window of
// its own where the person chose so (page_window.go), or the way asked for
// this once (openServerPageOnce).
type LocalBrowser struct{}

// OpenDevicePageAt opens the page for a device code at a server's origin in
// the system's browser, going on at next. Only such a page opens: what a
// code looks like is the server's own rule (app.DeviceCodePage), and the
// origin is a web server's, nothing more.
func (*LocalBrowser) OpenDevicePageAt(profile, origin, code, next, once string) error {
	base, ok := browserOrigin(origin)
	if !ok {
		return errors.New("only a server's address opens")
	}
	page, ok := app.DeviceCodePage(code, next)
	if !ok {
		return errors.New("only a device code's page opens")
	}
	letBrowserTakeFront()
	return openServerPageOnce(markedPage(profile, base+page), once)
}

// OpenPageAt opens a page of a server in the system's browser, where its own
// sign-in signs it in: for a server whose rules make no device code.
func (*LocalBrowser) OpenPageAt(profile, origin, path, once string) error {
	base, ok := browserOrigin(origin)
	if !ok || !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") || strings.HasPrefix(path, `/\`) {
		return errors.New("only a page of a server's address opens")
	}
	letBrowserTakeFront()
	return openServerPageOnce(markedPage(profile, base+path), once)
}

// browserOrigin is an http or https origin as the browser opens it, without
// a path, a query or a sign-in in it.
func browserOrigin(origin string) (string, bool) {
	parsed, err := url.Parse(strings.TrimSuffix(strings.TrimSpace(origin), "/"))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" ||
		parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Opaque != "" {
		return "", false
	}
	return parsed.Scheme + "://" + parsed.Host, true
}

// openServerPageOnce opens a page of a server the way asked for this once —
// "app" in a window of its own, "browser" in the browser, as the start
// screen's corner on the pages' card asks — and otherwise the way the
// person chose; the choice stays as it was either way.
func openServerPageOnce(address, once string) error {
	switch once {
	case "app":
		return openServerPageAs(address, true)
	case "browser":
		return openServerPageAs(address, false)
	}
	return openServerPage(address)
}
