//go:build linux

package fsnotify

import (
	"encoding/binary"
	"testing"

	"golang.org/x/sys/unix"
)

// TestInotifyEventAtUnaligned verifies that event headers are decoded
// correctly when they start at every possible byte offset inside the read
// buffer; a direct pointer cast to *unix.InotifyEvent breaks on ARMv5.
func TestInotifyEventAtUnaligned(t *testing.T) {
	raw := make([]byte, 64)
	for offset := uint32(0); offset < unix.SizeofInotifyEvent; offset++ {
		for i := uint32(0); i < unix.SizeofInotifyEvent; i++ {
			raw[offset+i] = 0
		}
		binary.NativeEndian.PutUint32(raw[offset+0:], 7)
		binary.NativeEndian.PutUint32(raw[offset+4:], unix.IN_MOVED_TO)
		binary.NativeEndian.PutUint32(raw[offset+8:], 0x1310)
		binary.NativeEndian.PutUint32(raw[offset+12:], 10)

		ev := inotifyEventAt(raw, offset)
		if ev.Wd != 7 || ev.Mask != unix.IN_MOVED_TO || ev.Cookie != 0x1310 || ev.Len != 10 {
			t.Fatalf("offset %d: decoded %+v, want wd=7 mask=%#x cookie=%#x len=10",
				offset, ev, unix.IN_MOVED_TO, 0x1310)
		}
	}
}
