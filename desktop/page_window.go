//go:build (darwin && !ios) || windows

package main

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Pages in a window of their own (the preferences' "페이지를 앱처럼 열기"):
// where the person chose so, every page of a server the app opens — a start
// screen card, a notice pressed in the menu bar or the tray, a link the app
// was opened with — opens not in a tab of their browser but in a window that
// is that server's alone. The browser still draws it; the app draws no page:
//
//   - the app a Chromium browser (Chrome, Edge) installed from the server's
//     pages, with its own icon in the Dock or the taskbar, where there is
//     one;
//   - else that browser's app window — one page, no tabs, no address bar —,
//     where the pages offer to install it (web/src/lib/installOffer.ts);
//   - else, on a Mac with no Chromium browser, the person's browser as
//     before, where Safari makes such an app with File › Add to Dock (the
//     start screen says so).
//
// Either window opens alone: a browser started for it doesn't bring back
// the windows it had open before. The choice is the person's, kept beside
// the app's data, and changes only from the app's preferences; it starts
// off, so pages open in the browser as they did. The start screen's corner
// on the pages' card opens them the other way once (openServerPageAs),
// leaving the choice as it was.

// pagesWindowFile keeps the choice.
const pagesWindowFile = "page-windows.json"

// browserDataEnvironment points a development build's page windows at a
// browser's other data folder (its --user-data-dir), as
// LEAFEN_DESKTOP_DATA_DIR points the app at other data, so a test build's
// windows never open in the person's own browser profile.
const browserDataEnvironment = "LEAFEN_DESKTOP_BROWSER_DATA"

type pagesWindowChoice struct {
	AsApp bool `json:"asApp"`
}

var pagesWindowMu sync.Mutex

func pagesOpenAsApp() bool {
	pagesWindowMu.Lock()
	defer pagesWindowMu.Unlock()
	path, err := besideData(pagesWindowFile)
	if err != nil {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	choice := pagesWindowChoice{}
	return json.Unmarshal(data, &choice) == nil && choice.AsApp
}

func setPagesOpenAsApp(asApp bool) error {
	pagesWindowMu.Lock()
	defer pagesWindowMu.Unlock()
	path, err := besideData(pagesWindowFile)
	if err != nil {
		return err
	}
	data, err := json.Marshal(pagesWindowChoice{AsApp: asApp})
	if err != nil {
		return err
	}
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, data, 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

// How a page window opens on this computer for a server (PagesWindowState.Way).
const (
	pagesWayInstalled = "installed"
	pagesWayWindow    = "window"
	pagesWayBrowser   = "browser"
)

// PagesWindowState is what the start screen and the preferences are told:
// the person's choice, and how a page window opens here for the server
// asked about — its installed app, a browser's app window, or the browser
// itself where no browser here makes one.
type PagesWindowState struct {
	AsApp bool   `json:"asApp"`
	Way   string `json:"way"`
}

// PagesWindow says how pages open for a server's origin.
func (*LocalBrowser) PagesWindow(origin string) PagesWindowState {
	return PagesWindowState{AsApp: pagesOpenAsApp(), Way: pagesWindowWay(origin)}
}

// SetPagesWindow keeps the person's choice.
func (browser *LocalBrowser) SetPagesWindow(asApp bool, origin string) (PagesWindowState, error) {
	if err := setPagesOpenAsApp(asApp); err != nil {
		return PagesWindowState{}, err
	}
	return browser.PagesWindow(origin), nil
}

func pagesWindowWay(origin string) string {
	base, ok := browserOrigin(origin)
	if !ok {
		return pagesWayBrowser
	}
	if _, ok := findInstalledApp(base); ok {
		return pagesWayInstalled
	}
	if len(chromiumBrowsers()) > 0 {
		return pagesWayWindow
	}
	return pagesWayBrowser
}

// openServerPage opens a page of a server — an address of its own, already
// checked as one — the way the person chose.
func openServerPage(address string) error {
	return openServerPageAs(address, pagesOpenAsApp())
}

// openServerPageAs opens a page of a server in a window of its own where
// asApp, else (or where none opens) in their browser, whatever the person
// chose.
func openServerPageAs(address string, asApp bool) error {
	if asApp && openPageWindow(address) {
		return nil
	}
	return application.Get().Browser.OpenURL(address)
}

// openPageWindow opens an address in the server's installed app, at that
// address, else in a Chromium browser's app window; false where neither
// opened. A browser opens its app window for an address as a plain one,
// never in the app it installed (Chrome 159), so the app is asked for by
// its id.
func openPageWindow(address string) bool {
	parsed, err := url.Parse(address)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return false
	}
	letBrowserTakeFront()
	if app, ok := findInstalledApp(parsed.Scheme + "://" + parsed.Host); ok &&
		app.browser.launch(app.browser.arguments("--profile-directory="+app.profile, "--app-id="+app.id,
			"--app-launch-url-for-shortcuts-menu-item="+address)) == nil {
		return true
	}
	for _, browser := range chromiumBrowsers() {
		arguments := []string{"--app=" + address}
		if profile := lastUsedProfile(browser.dataDir); profile != "" {
			arguments = append([]string{"--profile-directory=" + profile}, arguments...)
		}
		if browser.launch(browser.arguments(arguments...)) == nil {
			return true
		}
	}
	return false
}

// chromiumBrowser is a Chromium browser on this computer that makes app
// windows and installs a site's pages as an app: its data folder and how it
// starts (page_window_darwin.go, page_window_windows.go).
type chromiumBrowser struct {
	// bundle is a Mac browser's bundle id.
	bundle  string
	dataDir string
	// own says the data folder is a development build's
	// (browserDataEnvironment), which every start names.
	own    bool
	launch func(arguments []string) error
}

// browserWebApp is the app a browser installed from a server's pages: the
// browser, the profile it is installed in and its id.
type browserWebApp struct {
	browser     chromiumBrowser
	profile, id string
}

// arguments are a start's own, after the data folder a development build
// names.
func (browser chromiumBrowser) arguments(arguments ...string) []string {
	if browser.own {
		return append([]string{"--user-data-dir=" + browser.dataDir}, arguments...)
	}
	return arguments
}

// developmentBrowserData is the browser data folder a development build
// names, "" for the person's own.
func developmentBrowserData() string {
	return strings.TrimSpace(os.Getenv(browserDataEnvironment))
}

// lastUsedProfile is the profile a browser last used, as its Local State
// names it, "" where it names none.
func lastUsedProfile(dataDir string) string {
	state := browserLocalState(dataDir)
	if safeProfileName(state.Profile.LastUsed) {
		return state.Profile.LastUsed
	}
	return ""
}

// localState is what the app reads of a browser's Local State: its last
// used profile, and the profiles each installed app is in.
type localState struct {
	Profile struct {
		LastUsed string `json:"last_used"`
	} `json:"profile"`
	AppShims map[string]struct {
		InstalledProfiles  []string `json:"installed_profiles"`
		LastActiveProfiles []string `json:"last_active_profiles"`
	} `json:"app_shims"`
}

func browserLocalState(dataDir string) localState {
	state := localState{}
	if data, err := os.ReadFile(filepath.Join(dataDir, "Local State")); err == nil {
		_ = json.Unmarshal(data, &state)
	}
	return state
}

// safeProfileName is a profile folder's own name, nothing that leaves the
// data folder.
func safeProfileName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, `/\`)
}
