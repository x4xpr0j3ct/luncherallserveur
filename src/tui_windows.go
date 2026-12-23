package main

import (
	"os"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	procReadInput  = windows.NewLazySystemDLL("kernel32.dll").NewProc("ReadConsoleInputW")
	procInputCount = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetNumberOfConsoleInputEvents")
)

// inputRecord : INPUT_RECORD de Windows, pour un évènement clavier.
type inputRecord struct {
	eventType uint16
	_         uint16
	keyDown   int32
	repeat    uint16
	vk        uint16
	scan      uint16
	char      uint16
	state     uint32
}

func termSize() (cols, rows int, ok bool) {
	var i windows.ConsoleScreenBufferInfo
	if windows.GetConsoleScreenBufferInfo(windows.Handle(os.Stdout.Fd()), &i) != nil {
		return 0, 0, false
	}
	return int(i.Window.Right-i.Window.Left) + 1, int(i.Window.Bottom-i.Window.Top) + 1, true
}

// rawMode : Ctrl+C arrive comme une touche pendant le menu.
func rawMode() (func(), error) {
	h := windows.Handle(os.Stdin.Fd())
	var old uint32
	if err := windows.GetConsoleMode(h, &old); err != nil {
		return nil, err
	}
	if err := windows.SetConsoleMode(h, old&^(windows.ENABLE_PROCESSED_INPUT|windows.ENABLE_LINE_INPUT|windows.ENABLE_ECHO_INPUT)); err != nil {
		return nil, err
	}
	return func() { _ = windows.SetConsoleMode(h, old) }, nil
}

func readKey(wait time.Duration) (keyPress, error) {
	h := windows.Handle(os.Stdin.Fd())
	end := time.Now().Add(wait)
	for {
		var count uint32
		if r, _, err := procInputCount.Call(uintptr(h), uintptr(unsafe.Pointer(&count))); r == 0 {
			return keyPress{}, err
		}
		if count == 0 {
			if time.Now().After(end) {
				return keyPress{}, nil
			}
			time.Sleep(15 * time.Millisecond)
			continue
		}
		var rec inputRecord
		var n uint32
		if r, _, err := procReadInput.Call(uintptr(h), uintptr(unsafe.Pointer(&rec)), 1, uintptr(unsafe.Pointer(&n))); r == 0 {
			return keyPress{}, err
		}
		if rec.eventType != 1 || rec.keyDown == 0 { // souris, fenêtre, touche relâchée
			continue
		}
		code := map[uint16]int{0x26: keyUp, 0x28: keyDown, 0x21: keyPageUp, 0x22: keyPageDown, 0x24: keyHome, 0x23: keyEnd, 0x0D: keyEnter, 0x1B: keyBack}[rec.vk]
		switch {
		case code != 0:
			return keyPress{code: code}, nil
		case rec.char == 3:
			return keyPress{code: keyBack}, nil
		case rec.char >= ' ':
			return keyPress{code: keyChar, r: rune(rec.char)}, nil
		}
	}
}
