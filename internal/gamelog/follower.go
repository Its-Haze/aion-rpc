package gamelog

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ErrNoLog reports that the running game has no log yet, or that the game
// stopped writing one where the app looks.
var ErrNoLog = errors.New("gamelog: no Aion 2 log file")

const (
	logSuffix = ".breadcrumb.log"
	// startSlack covers the gap between the game writing its first line and the
	// app noticing the process, which it checks every few seconds.
	startSlack = 2 * time.Minute
	// rescanEvery is how many polls pass between checks for a newer file.
	rescanEvery = 15
)

// Follower reads new lines from the current game's log. Use it from one
// goroutine at a time.
type Follower struct {
	dir string

	notBefore time.Time
	path      string
	offset    int64
	partial   []byte
	polls     int
}

// NewFollower builds a Follower over dir. An empty dir means the real one.
func NewFollower(dir string) *Follower {
	if dir == "" {
		dir = DefaultDir()
	}
	return &Follower{dir: dir}
}

// DefaultDir is where the Steam version of Aion 2 writes its session logs.
func DefaultDir() string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return ""
	}
	return filepath.Join(local, "NCSOFT", "NccrData", "com.ncsoft.aion2global")
}

// Begin starts over for a new game process. seenStarting is when the app saw
// it start, or zero when the game was already running before the app.
func (f *Follower) Begin(seenStarting time.Time) {
	f.notBefore = time.Time{}
	if !seenStarting.IsZero() {
		f.notBefore = seenStarting.Add(-startSlack)
	}
	f.open("")
}

func (f *Follower) open(path string) {
	f.path, f.offset, f.partial, f.polls = path, 0, nil, 0
}

// Poll returns the events written since the last call. restarted reports that
// the events come from a different file, so earlier ones no longer apply.
func (f *Follower) Poll() (events []Event, restarted bool, err error) {
	f.polls++
	if f.path == "" || f.polls%rescanEvery == 0 {
		path, err := f.newest()
		if err != nil {
			return nil, false, err
		}
		if path != f.path {
			f.open(path)
			restarted = true
		}
	}
	events, err = f.read()
	return events, restarted, err
}

// newest picks the most recently created log. The names are random, and the
// write time of an old file can be newer than the start of a new one.
func (f *Follower) newest() (string, error) {
	if f.dir == "" {
		return "", ErrNoLog
	}
	entries, err := os.ReadDir(f.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return "", ErrNoLog
		}
		return "", fmt.Errorf("gamelog: listing logs: %w", err)
	}

	var best string
	var bestAt time.Time
	for _, e := range entries {
		// The suffix also keeps the app away from the crash reporter's other
		// files in this folder, which hold account details.
		if e.IsDir() || !strings.HasSuffix(e.Name(), logSuffix) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		at := createdAt(info)
		if at.Before(f.notBefore) || !at.After(bestAt) {
			continue
		}
		best, bestAt = filepath.Join(f.dir, e.Name()), at
	}
	if best == "" {
		return "", ErrNoLog
	}
	return best, nil
}

// read parses what was appended since the last call. A half-written last line
// waits for its end. The directory reports size 0 for a live file, so it reads.
func (f *Follower) read() ([]Event, error) {
	file, err := os.Open(f.path)
	if err != nil {
		f.open("")
		if os.IsNotExist(err) {
			return nil, ErrNoLog
		}
		return nil, fmt.Errorf("gamelog: opening the log: %w", err)
	}
	defer file.Close()

	if _, err := file.Seek(f.offset, io.SeekStart); err != nil {
		return nil, fmt.Errorf("gamelog: seeking the log: %w", err)
	}
	blob, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("gamelog: reading the log: %w", err)
	}
	f.offset += int64(len(blob))

	data := append(f.partial, blob...)
	end := bytes.LastIndexByte(data, '\n') + 1
	f.partial = append([]byte(nil), data[end:]...)

	var events []Event
	for _, line := range strings.Split(string(data[:end]), "\n") {
		if ev, ok := Parse(line); ok {
			events = append(events, ev)
		}
	}
	return events, nil
}
