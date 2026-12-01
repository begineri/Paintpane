//go:build !windows

package ui

// installTrayPopup does nothing outside Windows: the native tray menu shows.
func (sa *SpiceApp) installTrayPopup() {}

// setSystrayTooltip is nil outside Windows: the tooltip is a Windows feature here (U1).
var setSystrayTooltip func(string)
