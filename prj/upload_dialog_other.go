//go:build !windows

package main

import (
	"context"
	"errors"

	"github.com/ncruces/zenity"
)

func selectUploadFolders(ctx context.Context) ([]string, error) {
	opts := []zenity.Option{zenity.Title("选择上传目录（可多选）"), zenity.Directory(), zenity.Context(ctx), zenity.Modal()}
	paths, err := zenity.SelectFileMultiple(opts...)
	if errors.Is(err, zenity.ErrCanceled) {
		return []string{}, nil
	}
	return paths, err
}

func runFolderPickerHelper() error { return nil }
