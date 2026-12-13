//go:build darwin && !ios

package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework Foundation
#include <stdlib.h>
#include <string.h>
#import <AppKit/AppKit.h>

// leafenAppInstalled is 1 where an app of the bundle id is on this Mac.
static int leafenAppInstalled(const char *bundle) {
	NSString *identifier = [NSString stringWithUTF8String:bundle];
	return [[NSWorkspace sharedWorkspace] URLForApplicationWithBundleIdentifier:identifier] != nil ? 1 : 0;
}

// leafenDefaultBrowser is the bundle id of the app that opens web pages on
// this Mac, "" where none; the caller frees it.
static char *leafenDefaultBrowser(void) {
	NSURL *app = [[NSWorkspace sharedWorkspace] URLForApplicationToOpenURL:[NSURL URLWithString:@"http://127.0.0.1/"]];
	NSString *identifier = app != nil ? [[NSBundle bundleWithURL:app] bundleIdentifier] : nil;
	return strdup(identifier != nil ? [identifier UTF8String] : "");
}

// leafenShimInfo is what the Info.plist of an app a Chromium browser
// installed says of it — its id, start address, data folder and browser,
// one a line —, "" where it says none; the caller frees it.
static char *leafenShimInfo(const char *path) {
	NSDictionary *info = [NSDictionary dictionaryWithContentsOfFile:[NSString stringWithUTF8String:path]];
	NSArray *keys = @[@"CrAppModeShortcutID", @"CrAppModeShortcutURL", @"CrAppModeUserDataDir", @"CrBundleIdentifier"];
	NSMutableArray *values = [NSMutableArray array];
	for (NSString *key in keys) {
		id value = info[key];
		if (![value isKindOfClass:[NSString class]] || [value containsString:@"\n"]) return strdup("");
		[values addObject:value];
	}
	return strdup([[values componentsJoinedByString:@"\n"] UTF8String]);
}
*/
import "C"

import (
	"context"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unsafe"
)

// The Mac's Chromium browsers that make app windows: Chrome and Edge, by
// their bundle ids and data folders.
var macChromiumBrowsers = []struct{ bundle, data string }{
	{"com.google.Chrome", "Google/Chrome"},
	{"com.microsoft.edgemac", "Microsoft Edge"},
}

// macWebAppFolders are where Chrome and Edge put the apps they install, in
// the person's own Applications folder.
var macWebAppFolders = []string{"Chrome Apps.localized", "Edge Apps.localized"}

// chromiumBrowsers are the Chromium browsers on this Mac, the one that opens
// web pages first.
func chromiumBrowsers() []chromiumBrowser {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	defaultBrowser := C.leafenDefaultBrowser()
	first := C.GoString(defaultBrowser)
	C.free(unsafe.Pointer(defaultBrowser))
	order := slices.Clone(macChromiumBrowsers)
	slices.SortStableFunc(order, func(a, b struct{ bundle, data string }) int {
		switch {
		case a.bundle == first && b.bundle != first:
			return -1
		case b.bundle == first && a.bundle != first:
			return 1
		}
		return 0
	})
	development := developmentBrowserData()
	browsers := []chromiumBrowser{}
	for _, candidate := range order {
		bundle := C.CString(candidate.bundle)
		installed := C.leafenAppInstalled(bundle) == 1
		C.free(unsafe.Pointer(bundle))
		if !installed {
			continue
		}
		browser := chromiumBrowser{bundle: candidate.bundle, dataDir: filepath.Join(home, "Library", "Application Support", candidate.data),
			launch: func(arguments []string) error { return openMacBrowser(candidate.bundle, arguments) }}
		if development != "" {
			// A development build's windows open in one browser, on its own data.
			browser.dataDir, browser.own = development, true
			return []chromiumBrowser{browser}
		}
		browsers = append(browsers, browser)
	}
	return browsers
}

// openMacBrowser starts a browser with arguments through Launch Services,
// as a start of its own: a browser already running takes them from the
// start, which then ends; one not running starts with them, its own app
// and not one the app started.
func openMacBrowser(bundle string, arguments []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "/usr/bin/open", append([]string{"-n", "-b", bundle, "--args"}, arguments...)...).Run()
}

// findInstalledApp is the app a Chromium browser on this Mac installed from
// a server's pages (origin): an app of the browser's own data folder whose
// start address is on that server, in a profile the browser's Local State
// says it is installed in — the last active first.
func findInstalledApp(origin string) (browserWebApp, bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		return browserWebApp{}, false
	}
	shims := []string{}
	for _, folder := range macWebAppFolders {
		found, _ := filepath.Glob(filepath.Join(home, "Applications", folder, "*.app"))
		shims = append(shims, found...)
	}
	for _, browser := range chromiumBrowsers() {
		state := browserLocalState(browser.dataDir)
		for _, shim := range shims {
			path := C.CString(filepath.Join(shim, "Contents", "Info.plist"))
			info := C.leafenShimInfo(path)
			C.free(unsafe.Pointer(path))
			fields := strings.Split(C.GoString(info), "\n")
			C.free(unsafe.Pointer(info))
			if len(fields) != 4 {
				continue
			}
			id, start, data, bundle := fields[0], fields[1], fields[2], fields[3]
			if bundle != browser.bundle || !strings.HasPrefix(data, browser.dataDir+string(filepath.Separator)) || !sameOrigin(start, origin) {
				continue
			}
			registered, ok := state.AppShims[id]
			if !ok {
				continue
			}
			for _, profile := range append(slices.Clone(registered.LastActiveProfiles), registered.InstalledProfiles...) {
				if safeProfileName(profile) && slices.Contains(registered.InstalledProfiles, profile) {
					return browserWebApp{browser: browser, profile: profile, id: id}, true
				}
			}
		}
	}
	return browserWebApp{}, false
}

// sameOrigin says whether an address is on an origin.
func sameOrigin(address, origin string) bool {
	parsed, err := url.Parse(address)
	return err == nil && parsed.Host != "" && strings.EqualFold(parsed.Scheme+"://"+parsed.Host, origin)
}
