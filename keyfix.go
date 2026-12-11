package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	busUSB     = 0x03
	busVirtual = 0x06

	eventSync   = 0
	eventKey    = 1
	eventMisc   = 4
	miscScan    = 4
	syncDropped = 3
	keyNext     = 163
	keyPrevious = 165
	keyMax      = 0x2ff

	evGetID    = 0x80084502
	evGrab     = 0x40044590
	uiSetEvent = 0x40045564
	uiSetKey   = 0x40045565
	uiSetMisc  = 0x40045568
	uiSetup    = 0x405c5503
	uiCreate   = 0x5501

	eventSize = 24 // sizeof(struct input_event) on arm64.
)

//go:uintptrescapes
func ioctl(fd int, request, arg uintptr) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), request, arg)
	if errno != 0 {
		return errno
	}
	return nil
}

func readRequest(number, size uintptr) uintptr { return 0x80004500 | size<<16 | number }

func hasTrackKeys(fd int) bool {
	var keys [(keyMax + 1) / 8]byte
	if ioctl(fd, readRequest(0x20+eventKey, uintptr(len(keys))), uintptr(unsafe.Pointer(&keys[0]))) != nil {
		return false
	}
	return keys[keyNext/8]&(1<<(keyNext%8)) != 0 && keys[keyPrevious/8]&(1<<(keyPrevious%8)) != 0
}

func hasAudioInterface(devicePath string) bool {
	interfaces, err := filepath.Glob(filepath.Join(devicePath, filepath.Base(devicePath)+":*"))
	if err != nil {
		return false
	}
	for _, interfacePath := range interfaces {
		classBytes, err := os.ReadFile(filepath.Join(interfacePath, "bInterfaceClass"))
		if err != nil {
			continue
		}
		class, err := strconv.ParseUint(strings.TrimSpace(string(classBytes)), 16, 8)
		if err == nil && class == 0x01 {
			return true
		}
	}
	return false
}

func isUSBHeadsetControl(fd int, eventPath string) bool {
	var id [4]uint16
	if ioctl(fd, evGetID, uintptr(unsafe.Pointer(&id[0]))) != nil || id[0] != busUSB || !hasTrackKeys(fd) {
		return false
	}
	devicePath, err := filepath.EvalSymlinks(filepath.Join("/sys/class/input", filepath.Base(eventPath), "device"))
	if err != nil {
		return false
	}
	for currentPath := devicePath; currentPath != "/"; currentPath = filepath.Dir(currentPath) {
		if _, err := os.Stat(filepath.Join(currentPath, "idVendor")); err == nil {
			return hasAudioInterface(currentPath)
		}
	}
	return false
}

func openMirror(source int) (int, error) {
	var keys [(keyMax + 1) / 8]byte
	if err := ioctl(source, readRequest(0x20+eventKey, uintptr(len(keys))), uintptr(unsafe.Pointer(&keys[0]))); err != nil {
		return -1, err
	}
	fd, err := syscall.Open("/dev/uinput", syscall.O_WRONLY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return -1, err
	}
	ok := false
	defer func() {
		if !ok {
			syscall.Close(fd)
		}
	}()
	if err := ioctl(fd, uiSetEvent, eventKey); err != nil {
		return -1, err
	}
	if err := ioctl(fd, uiSetEvent, eventMisc); err != nil {
		return -1, err
	}
	if err := ioctl(fd, uiSetMisc, miscScan); err != nil {
		return -1, err
	}
	for key := 0; key <= keyMax; key++ {
		if key != keyNext && key != keyPrevious && keys[key/8]&(1<<(key%8)) != 0 {
			if err := ioctl(fd, uiSetKey, uintptr(key)); err != nil {
				return -1, err
			}
		}
	}
	var setup [92]byte // struct uinput_setup.
	binary.LittleEndian.PutUint16(setup[:], busVirtual)
	copy(setup[8:88], "HyperOS Headset Key Fix")
	if err := ioctl(fd, uiSetup, uintptr(unsafe.Pointer(&setup[0]))); err != nil {
		return -1, err
	}
	if err := ioctl(fd, uiCreate, 0); err != nil {
		return -1, err
	}
	ok = true
	return fd, nil
}

func sendEvent(fd int, event []byte) error {
	for {
		n, err := syscall.Write(fd, event)
		if err == syscall.EINTR {
			continue
		}
		if err == nil && n != eventSize {
			return errors.New("short write to uinput")
		}
		return err
	}
}

func dispatchTrack(code uint16) error {
	key := "next"
	if code == keyPrevious {
		key = "previous"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, "/system/bin/cmd", "media_session", "dispatch", key).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", key, err, strings.TrimSpace(string(output)))
	}
	log.Printf("dispatched %s", key)
	return nil
}

func forward(source, mirror int) error {
	var buffer [eventSize * 32]byte
	var scan [eventSize]byte
	haveScan := false
	for {
		n, err := syscall.Read(source, buffer[:])
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return err
		}
		if n == 0 || n%eventSize != 0 {
			return errors.New("input ended or returned a partial event")
		}
		for offset := 0; offset < n; offset += eventSize {
			event := buffer[offset : offset+eventSize]
			typ := binary.LittleEndian.Uint16(event[16:18])
			code := binary.LittleEndian.Uint16(event[18:20])
			switch {
			case typ == eventMisc && code == miscScan:
				copy(scan[:], event)
				haveScan = true
				continue
			case typ == eventKey && (code == keyNext || code == keyPrevious):
				haveScan = false
				if binary.LittleEndian.Uint32(event[20:24]) == 1 {
					if err := dispatchTrack(code); err != nil {
						return err
					}
				}
				continue
			case typ == eventKey:
				if haveScan {
					if err := sendEvent(mirror, scan[:]); err != nil {
						return err
					}
				}
			case typ == eventSync && code == syncDropped:
				return errors.New("input queue overflow")
			case typ == eventSync:
			default:
				continue
			}
			haveScan = false
			if err := sendEvent(mirror, event); err != nil {
				return err
			}
		}
	}
}

func bridge(source int, path string) error {
	mirror, err := openMirror(source)
	if err != nil {
		return fmt.Errorf("create virtual remote: %w", err)
	}
	defer syscall.Close(mirror)
	// Give Android time to register the virtual remote before intercepting input.
	time.Sleep(500 * time.Millisecond)
	// Events queued during setup were already delivered to Android.
	if err := syscall.SetNonblock(source, true); err != nil {
		return err
	}
	var pending [eventSize * 32]byte
	for {
		n, err := syscall.Read(source, pending[:])
		if err == syscall.EAGAIN {
			break
		}
		if err != nil && err != syscall.EINTR {
			return err
		}
		if n == 0 && err == nil {
			return errors.New("input disconnected during setup")
		}
	}
	if err := syscall.SetNonblock(source, false); err != nil {
		return err
	}
	if err := ioctl(source, evGrab, 1); err != nil {
		return fmt.Errorf("grab USB headset controls: %w", err)
	}
	defer ioctl(source, evGrab, 0)
	log.Printf("handling %s", path)
	return forward(source, mirror)
}

func main() {
	for {
		paths, _ := filepath.Glob("/dev/input/event*")
		for _, path := range paths {
			fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
			if err != nil {
				continue
			}
			if isUSBHeadsetControl(fd, path) {
				if err := bridge(fd, path); err != syscall.ENODEV {
					log.Printf("%s: %v", path, err)
				}
			}
			syscall.Close(fd)
		}
		time.Sleep(time.Second)
	}
}
