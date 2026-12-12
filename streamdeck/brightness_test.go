package streamdeck

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"
	"testing/synctest"
	"time"
)

func TestSetBrightnessSendsTheModelFeatureReport(t *testing.T) {
	legacy := []byte{0x05, 0x55, 0xaa, 0xd1, 0x01}
	modern := []byte{0x03, 0x08}
	for _, tc := range []struct {
		product uint16
		prefix  []byte
		size    int
	}{
		{0x0060, legacy, 17},
		{0x0063, legacy, 17},
		{0x0090, legacy, 32},
		{0x006c, modern, 32},
		{0x006d, modern, 32},
		{0x0080, modern, 32},
		{0x0084, modern, 32},
	} {
		spec, _ := lookupModel(tc.product)
		t.Run(spec.model.Name, func(t *testing.T) {
			d, wire := testDeckFor(t, tc.product, nil)
			for _, percent := range []int{0, 1, 42, 100} {
				if err := d.SetBrightness(percent); err != nil {
					t.Fatalf("SetBrightness(%d) = %v", percent, err)
				}
				want := make([]byte, tc.size)
				copy(want, tc.prefix)
				want[len(tc.prefix)] = byte(percent)
				got := wire.features[len(wire.features)-1]
				if !bytes.Equal(got, want) {
					t.Fatalf("SetBrightness(%d) report = % x, want % x", percent, got, want)
				}
			}
			if len(wire.output) != 0 {
				t.Fatalf("brightness used %d output reports", len(wire.output))
			}
		})
	}
}

func TestSetBrightnessRejectsOutOfRangeValues(t *testing.T) {
	d, wire := testDeck(t, nil)
	for _, percent := range []int{-1, 101, 255} {
		if err := d.SetBrightness(percent); err == nil {
			t.Fatalf("SetBrightness(%d) accepted", percent)
		}
	}
	if len(wire.features) != 0 {
		t.Fatalf("rejected values sent %d feature reports", len(wire.features))
	}
}

func TestSetBrightnessAfterClose(t *testing.T) {
	d, wire := testDeckFor(t, 0x0080, nil)
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if err := d.SetBrightness(50); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("SetBrightness after Close = %v, want os.ErrClosed", err)
	}
	if len(wire.features) != 0 {
		t.Fatalf("closed device sent %d feature reports", len(wire.features))
	}
}

func TestSetBrightnessRetriesTransientFailures(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d, wire := testDeckFor(t, 0x0063, nil)
		failures := 2
		wire.sendFeature = func([]byte) error {
			if failures > 0 {
				failures--
				return io.ErrUnexpectedEOF
			}
			return nil
		}
		start := time.Now()
		if err := d.SetBrightness(30); err != nil {
			t.Fatal(err)
		}
		if len(wire.features) != 3 {
			t.Fatalf("sent %d reports, want 3", len(wire.features))
		}
		if elapsed := time.Since(start); elapsed != 30*time.Millisecond {
			t.Fatalf("retry delays = %v, want 30ms", elapsed)
		}

		wire.features = nil
		wire.sendFeature = func([]byte) error { return io.ErrUnexpectedEOF }
		if err := d.SetBrightness(30); !errors.Is(err, io.ErrUnexpectedEOF) || len(wire.features) != 3 {
			t.Fatalf("persistent failure = %v after %d reports", err, len(wire.features))
		}

		wire.features = nil
		wire.sendFeature = func([]byte) error { return ErrUnsupported }
		if err := d.SetBrightness(30); !errors.Is(err, ErrUnsupported) || len(wire.features) != 1 {
			t.Fatalf("unsupported = %v after %d reports", err, len(wire.features))
		}
	})
}
