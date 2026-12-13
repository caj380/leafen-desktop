//go:build !((darwin && !ios) || windows)

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// markedPage: a phone's app keeps no mark for its computer
// (browser_open_desktop.go).
func markedPage(_, address string) string { return address }

// openServerPageAs: a phone has no window of a server's own; its pages open
// in its browser either way (page_window.go).
func openServerPageAs(address string, _ bool) error { return openServerPage(address) }

// openServerPage: a phone opens a server's page in its browser
// (page_window.go).
func openServerPage(address string) error { return application.Get().Browser.OpenURL(address) }
