//go:build !windows

package watcher

import "os"

func statWatchPath(path string) (os.FileInfo, error) {
	return os.Stat(path)
}
