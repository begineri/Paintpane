//go:build !windows

package activity

func fullScreen() (bool, string) { return false, "" }
