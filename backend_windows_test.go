//go:build windows

// Note: do not add a test here unless the behaviour is truly specific to this
// backend. fsnotify is a cross-platform library: most tests should be as a
// "script" in testdata/ or in fsnotify_test.go. See CONTRIBUTING.md.

package fsnotify

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// Issue #807: sendError must not consume a pending Close() request from the
// done channel. sendEvent puts the request back so the reader can service it;
// sendError used to drop it, leaving Close() blocked forever when a second
// error was pending at the same time Close() signalled the reader.
func TestSendErrorKeepsCloseRequest(t *testing.T) {
	w := &readDirChangesW{
		Errors: make(chan error), // no reader: force the w.done case in sendError
		done:   make(chan chan<- error, 1),
	}
	closeReq := make(chan error)
	w.done <- closeReq // simulate Close() signalling the reader

	if got := w.sendError(errors.New("boom")); got {
		t.Fatal("sendError reported success although the watcher is closing")
	}

	// The close request must still be available to the reader loop.
	select {
	case ch := <-w.done:
		if ch != closeReq {
			t.Fatal("sendError returned a different close request")
		}
	case <-time.After(time.Second):
		t.Fatal("sendError dropped the close request; Close() would block forever")
	}
}

func TestRemoveState(t *testing.T) {
	// TODO: the Windows backend is too confusing; needs some serious attention.
	t.Skip("broken test")

	var (
		tmp  = t.TempDir()
		dir  = join(tmp, "dir")
		file = join(dir, "file")
	)
	mkdir(t, dir)
	touch(t, file)

	w := newWatcher(t, tmp)
	addWatch(t, w, tmp)
	addWatch(t, w, file)

	check := func(want int) {
		t.Helper()
		if len(w.b.(*readDirChangesW).watches) != want {
			var d []string
			for k, v := range w.b.(*readDirChangesW).watches {
				d = append(d, fmt.Sprintf("%#v = %#v", k, v))
			}
			t.Errorf("unexpected number of entries in w.watches (have %d, want %d):\n%v",
				len(w.b.(*readDirChangesW).watches), want, strings.Join(d, "\n"))
		}
	}

	check(2)

	// Shouldn't change internal state.
	if err := w.Add("/path-doesnt-exist"); err == nil {
		t.Fatal(err)
	}
	check(2)

	if err := w.Remove(file); err != nil {
		t.Fatal(err)
	}
	check(1)

	if err := w.Remove(tmp); err != nil {
		t.Fatal(err)
	}
	check(0)

	// Make sure Close() cleans up everything.
	addWatch(t, w, tmp)
	addWatch(t, w, file)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	check(0)
}

func TestWindowsRemWatch(t *testing.T) {
	tmp := t.TempDir()

	touch(t, tmp, "file")

	w := newWatcher(t)
	defer w.Close()

	addWatch(t, w, tmp)
	if err := w.Remove(tmp); err != nil {
		t.Fatalf("Could not remove the watch: %v", err)
	}
	if err := w.b.(*readDirChangesW).remWatch(tmp); err == nil {
		t.Fatal("Should be fail with closed handle")
	}
}
