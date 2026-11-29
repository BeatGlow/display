package ioctl

import (
	"fmt"
	"syscall"
	"unsafe"
)

// Mode is the IOCTL mode.
type Mode uint8

const (
	// None indicates that an ioctl command transfers no data.
	None Mode = iota
	// Write indicates that the caller writes data to the device.
	Write
	// Read indicates that the caller reads data from the device.
	Read
)

// Command is an encoded ioctl request.
type Command uintptr

// String returns a readable representation of the ioctl request.
func (c Command) String() string {
	return fmt.Sprintf("ioctl (%d bytes) 0x%04x", c>>16&ioctlSizeMask, uintptr(c&0xffff))
}

// Do encodes and executes an ioctl request using the size and address of *ptr.
// T must have the layout of the kernel's argument type.
func Do[T any](fd uintptr, mode Mode, request uintptr, ptr *T) error {
	command := Encode(mode, uint16(unsafe.Sizeof(*ptr)), request)
	return doPointer(fd, command, unsafe.Pointer(ptr))
}

func doPointer(fd uintptr, command Command, ptr unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, uintptr(command), uintptr(ptr))
	if errno != 0 {
		return fmt.Errorf("ioctl %s failed: %v", command, errno)
	}
	return nil
}

// Call does a plain ioctl system call.
func Call(fd, command, arg uintptr) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, command, arg)
	if errno != 0 {
		return fmt.Errorf("ioctl %s failed: %v", Command(command), errno)
	}
	return nil
}
