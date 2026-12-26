//go:build !windows

package gamelog

import (
	"io/fs"
	"time"
)

func createdAt(info fs.FileInfo) time.Time { return info.ModTime() }
