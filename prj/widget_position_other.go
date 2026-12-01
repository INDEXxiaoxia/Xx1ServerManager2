//go:build !windows

package main

func positionAlertWidget(title string) func() { return func() {} }

func clampAlertWidget(title string) {}
