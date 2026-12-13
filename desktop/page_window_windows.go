//go:build windows

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// Windows' Chromium browsers that make app windows: Edge, always there, and
// Chrome, by their program names (App Paths), their data folders and the
// name their web page links carry as the default (UrlAssociations).
var windowsChromiumBrowsers = []struct{ program, data, links string }{
	{"msedge.exe", `Microsoft\Edge\User Data`, "MSEdgeHTM"},
	{"chrome.exe", `Google\Chrome\User Data`, "ChromeHTML"},
}

// chromiumBrowsers are the Chromium browsers on this computer, the one that
// opens web pages first, else Edge.
func chromiumBrowsers() []chromiumBrowser {
	localData := os.Getenv("LOCALAPPDATA")
	if localData == "" {
		return nil
	}
	first := defaultBrowserLinks()
	order := slices.Clone(windowsChromiumBrowsers)
	slices.SortStableFunc(order, func(a, b struct{ program, data, links string }) int {
		switch {
		case a.links == first && b.links != first:
			return -1
		case b.links == first && a.links != first:
			return 1
		}
		return 0
	})
	development := developmentBrowserData()
	browsers := []chromiumBrowser{}
	for _, candidate := range order {
		program := browserProgram(candidate.program)
		if program == "" {
			continue
		}
		browser := chromiumBrowser{dataDir: filepath.Join(localData, candidate.data),
			launch: func(arguments []string) error { return startWindowsBrowser(program, arguments) }}
		if development != "" {
			// A development build's windows open in one browser, on its own data.
			browser.dataDir, browser.own = development, true
			return []chromiumBrowser{browser}
		}
		browsers = append(browsers, browser)
	}
	return browsers
}

// defaultBrowserLinks is the name the person's choice of browser gives web
// page links, "" where none was chosen.
func defaultBrowserLinks() string {
	key, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\Shell\Associations\UrlAssociations\https\UserChoice`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()
	links, _, err := key.GetStringValue("ProgId")
	if err != nil {
		return ""
	}
	return links
}

// browserProgram is where a browser's program is, as it registered itself
// (App Paths, the person's own over the machine's), "" where it isn't.
func browserProgram(name string) string {
	for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		key, err := registry.OpenKey(root, `Software\Microsoft\Windows\CurrentVersion\App Paths\`+name, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		program, _, err := key.GetStringValue("")
		key.Close()
		program = strings.Trim(strings.TrimSpace(program), `"`)
		if err != nil || program == "" {
			continue
		}
		if info, err := os.Stat(program); err == nil && !info.IsDir() {
			return program
		}
	}
	return ""
}

// startWindowsBrowser starts a browser with arguments and leaves it: a
// browser already running takes them from the start, which then ends.
func startWindowsBrowser(program string, arguments []string) error {
	command := exec.Command(program, arguments...)
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}

// findInstalledApp is the app Edge or Chrome installed from a server's pages
// (origin): one the browser's Local State says is installed in a profile
// (app_shims), whose start address that profile's own record of its apps
// puts on that server. Windows keeps no file naming an app's address the
// way a Mac's app bundle does, so the record is read where the browser
// keeps it, its Sync Data store, as it keeps it even with sync off; where
// it can't be read the browser's app window opens instead.
func findInstalledApp(origin string) (browserWebApp, bool) {
	for _, browser := range chromiumBrowsers() {
		state := browserLocalState(browser.dataDir)
		for id, registered := range state.AppShims {
			if !webAppIDPattern.MatchString(id) {
				continue
			}
			for _, profile := range append(slices.Clone(registered.LastActiveProfiles), registered.InstalledProfiles...) {
				if safeProfileName(profile) && slices.Contains(registered.InstalledProfiles, profile) &&
					strings.EqualFold(recordedWebAppOrigin(filepath.Join(browser.dataDir, profile), id), origin) {
					return browserWebApp{browser: browser, profile: profile, id: id}, true
				}
			}
		}
	}
	return browserWebApp{}, false
}

// webAppIDPattern is an app id as a Chromium browser spells it.
var webAppIDPattern = regexp.MustCompile(`^[a-p]{32}$`)

// webAppStartPattern is a web address as the record of an app keeps its
// start address, right after the record's key.
var webAppStartPattern = regexp.MustCompile(`https?://[A-Za-z0-9.\-\[\]:]+/`)

// recordedWebAppOrigin is the origin of an app's start address in a
// profile's record of its apps (Sync Data/LevelDB, its log and tables, under
// the key "web_apps-dt-<id>"), "" where none is found. The latest file
// that has it counts.
func recordedWebAppOrigin(profileDir, id string) string {
	files, _ := filepath.Glob(filepath.Join(profileDir, "Sync Data", "LevelDB", "*"))
	sort.Strings(files)
	key := []byte("web_apps-dt-" + id)
	found := ""
	for _, file := range files {
		if extension := filepath.Ext(file); extension != ".log" && extension != ".ldb" {
			continue
		}
		if info, err := os.Stat(file); err != nil || info.Size() > 64<<20 {
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		for at := bytes.Index(data, key); at >= 0; {
			rest := data[at+len(key):]
			if len(rest) > 64 {
				rest = rest[:64]
			}
			if start := webAppStartPattern.Find(rest); start != nil {
				found = strings.TrimSuffix(string(start), "/")
			}
			next := bytes.Index(data[at+len(key):], key)
			if next < 0 {
				break
			}
			at += len(key) + next
		}
	}
	return found
}
