package enter

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	uinputPath = "/dev/uinput"

	EV_KEY = 0x01
	EV_SYN = 0x00

	KEY_ENTER = 28

	BUS_USB = 0x03

	UI_SET_EVBIT   = 0x40045564
	UI_SET_KEYBIT  = 0x40045565
	UI_DEV_CREATE  = 0x80045501
	UI_DEV_DESTROY = 0x80045501
)

type inputEvent struct {
	TimeSec  int64
	TimeUsec int64
	Type     uint16
	Code     uint16
	Value    int32
}

type uinputUserDev struct {
	Name       [80]byte
	IDBus      uint16
	IDVendor   uint16
	IDProduct  uint16
	IDVersion  uint16
	EffectsMax int16
	AbsMax     [64]int32
	AbsMin     [64]int32
	AbsFuzz    [64]int32
	AbsFlat    [64]int32
}

func SendEnterPress() error {
	f, err := os.OpenFile(uinputPath, os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("cannot open uinput: %w", err)
	}
	defer f.Close()

	fd := f.Fd()

	if err := ioctl(fd, UI_SET_EVBIT, uintptr(EV_KEY)); err != nil {
		return fmt.Errorf("cannot set EV_KEY: %w", err)
	}

	if err := ioctl(fd, UI_SET_KEYBIT, uintptr(KEY_ENTER)); err != nil {
		return fmt.Errorf("cannot set KEY_ENTER: %w", err)
	}

	var dev uinputUserDev
	copy(dev.Name[:], "gohowdy-enter\x00")
	dev.IDBus = BUS_USB
	dev.IDVendor = 1
	dev.IDProduct = 1
	dev.IDVersion = 1

	devBytes := (*[unsafe.Sizeof(dev)]byte)(unsafe.Pointer(&dev))[:]
	if _, err := f.Write(devBytes); err != nil {
		return fmt.Errorf("cannot write uinput user dev: %w", err)
	}

	if err := ioctl(fd, UI_DEV_CREATE, 0); err != nil {
		return fmt.Errorf("cannot create uinput device: %w", err)
	}

	writeEvent := func(evType, code uint16, value int32) error {
		var event inputEvent
		event.Type = evType
		event.Code = code
		event.Value = value
		eventBytes := (*[unsafe.Sizeof(event)]byte)(unsafe.Pointer(&event))[:]
		_, err := f.Write(eventBytes)
		return err
	}

	if err := writeEvent(EV_KEY, KEY_ENTER, 1); err != nil {
		return fmt.Errorf("cannot write key press: %w", err)
	}
	if err := writeEvent(EV_SYN, 0, 0); err != nil {
		return fmt.Errorf("cannot write syn: %w", err)
	}
	if err := writeEvent(EV_KEY, KEY_ENTER, 0); err != nil {
		return fmt.Errorf("cannot write key release: %w", err)
	}
	if err := writeEvent(EV_SYN, 0, 0); err != nil {
		return fmt.Errorf("cannot write syn: %w", err)
	}

	return nil
}

func ioctl(fd, op, arg uintptr) error {
	res, _, errno := syscall.RawSyscall(syscall.SYS_IOCTL, fd, op, arg)
	if res != 0 {
		return errno
	}
	return nil
}
