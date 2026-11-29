package ioctl_test

import (
	"os"
	"testing"

	"github.com/BeatGlow/display/internal/ioctl"
)

// TIOCGPTN is _IOR('T', 0x30, unsigned int) on Linux.
const getPTYNumber = 0x5430

func TestDoReadsPTYNumber(t *testing.T) {
	fd := openPTY(t).Fd()
	number := ^uint32(0)
	if err := ioctl.Do(fd, ioctl.Read, getPTYNumber, &number); err != nil {
		t.Fatal(err)
	}
	if number == ^uint32(0) {
		t.Fatal("the kernel did not write the PTY number")
	}
}

func BenchmarkDoReadPTYNumber(b *testing.B) {
	fd := openPTY(b).Fd()

	b.Run("reused", func(b *testing.B) {
		b.ReportAllocs()
		var number uint32
		for b.Loop() {
			if err := ioctl.Do(fd, ioctl.Read, getPTYNumber, &number); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("local", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			var number uint32
			if err := ioctl.Do(fd, ioctl.Read, getPTYNumber, &number); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func openPTY(t testing.TB) *os.File {
	t.Helper()
	file, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Skipf("open /dev/ptmx: %v", err)
	}
	t.Cleanup(func() {
		if err := file.Close(); err != nil {
			t.Error(err)
		}
	})
	return file
}
