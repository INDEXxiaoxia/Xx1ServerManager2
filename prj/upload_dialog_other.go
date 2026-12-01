//go:build !windows

package main

import "github.com/ncruces/zenity"

func folderDialogOwner() []zenity.Option { return nil }
