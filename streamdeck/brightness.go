package streamdeck

import (
	"fmt"
	"os"
)

// brightnessReport describes the feature report that sets the backlight.
// Its value byte follows the prefix, and the rest is zero padding.
type brightnessReport struct {
	prefix []byte
	size   int
}

var (
	// Elgato's Mini reference documents this report. The 2017 Original uses the
	// same bytes, with the 17-byte length used by python-elgato-streamdeck.
	shortLegacyBrightness = brightnessReport{prefix: []byte{0x05, 0x55, 0xaa, 0xd1, 0x01}, size: 17}
	longLegacyBrightness  = brightnessReport{prefix: []byte{0x05, 0x55, 0xaa, 0xd1, 0x01}, size: 32}
	// Set Backlight Brightness from Elgato's general HID reference.
	modernBrightness = brightnessReport{prefix: []byte{0x03, 0x08}, size: 32}
)

// SetBrightness sets the backlight of the keys, and of the touch strip where
// present, to percent of full brightness. It rejects values outside [0, 100]
// without contacting the device. Elgato does not document whether 0 switches
// the backlight off or only selects the dimmest level.
//
// Devices do not report their brightness, and the setting is not guaranteed to
// survive a reconnect or power cycle. Set it again after each Open.
// Transient HID failures get up to two retries.
func (d *Device) SetBrightness(percent int) error {
	if percent < 0 || percent > 100 {
		return fmt.Errorf("streamdeck: brightness %d outside [0, 100]", percent)
	}
	d.writeMu.Lock()
	defer d.writeMu.Unlock()
	if d.closed() {
		return os.ErrClosed
	}

	configuration := d.brightness
	var buffer [32]byte
	report := buffer[:configuration.size]
	copy(report, configuration.prefix)
	report[len(configuration.prefix)] = byte(percent)
	return d.retryHID("brightness update", func() error {
		return d.sendFeatureReport(report)
	})
}

func (d *Device) sendFeatureReport(report []byte) error {
	d.featureMu.Lock()
	defer d.featureMu.Unlock()
	if d.closed() {
		return os.ErrClosed
	}
	err := d.hid.sendFeatureReport(report)
	if d.closed() {
		return os.ErrClosed
	}
	if err != nil {
		return &hidTransferError{cause: err}
	}
	return nil
}
