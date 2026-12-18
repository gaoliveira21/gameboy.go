package timer

import "github.com/gaoliveira21/gameboy.go/pkg/memory"

const TimerInterruptId = 2

type Timer struct {
	DividerRegister int
	Counter         int

	mem memory.MemReadWriter
}

func NewTimer(mem memory.MemReadWriter) *Timer {
	return &Timer{
		mem: mem,
	}
}

func (t *Timer) Update(cycles uint) {
	t.DividerRegister += int(cycles)
	if t.DividerRegister >= 255 {
		t.DividerRegister = 0
		t.mem.Write(0xFF04, t.mem.Read(0xFF04)+1)
	}

	if t.isClockEnabled() {
		t.Counter += int(cycles)
		freq := t.getClockIncrementFreq()

		if t.Counter >= freq {
			t.Counter = 0

			if t.mem.Read(0xFF05) == 255 {
				t.mem.Write(0xFF05, t.mem.Read(0xFF06))
				t.requestInterrupt()
			} else {
				t.mem.Write(0xFF05, t.mem.Read(0xFF05)+1)
			}
		}
	}
}

func (t *Timer) requestInterrupt() {
	interruptFlag := t.mem.Read(0xFF0F)
	interruptFlag |= 1 << TimerInterruptId
	t.mem.Write(0xFF0F, interruptFlag)
}

func (t *Timer) isClockEnabled() bool {
	return t.getTimerControl()&0x04 == 0x04
}

func (t *Timer) getClockIncrementFreq() int {
	switch t.getTimerControl() & 0x3 {
	case 0x0:
		return 1024
	case 0x1:
		return 16
	case 0x2:
		return 64
	case 0x3:
		return 256
	default:
		return 1024
	}
}

func (t *Timer) getTimerControl() byte {
	return t.mem.Read(0xFF07)
}
