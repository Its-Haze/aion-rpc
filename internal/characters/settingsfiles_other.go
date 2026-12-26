//go:build !windows

package characters

import "time"

func steamDir() string { return "" }

func lastRead(string) (time.Time, bool) { return time.Time{}, false }
