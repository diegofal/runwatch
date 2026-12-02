package sysusage

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"runwatch/internal/domain"
)

// Reading the process list changes nothing on the PC and needs no rights.
func TestReadSeesThisProcessAndTheProcessors(t *testing.T) {
	before, err := Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if before.Cores < 1 || before.MemTotal <= 0 || before.MemUsed <= 0 || before.MemUsed > before.MemTotal {
		t.Fatalf("processors and memory: %+v", before)
	}
	me := -1
	for i, p := range before.Procs {
		if p.PID == os.Getpid() {
			me = i
		}
	}
	if me < 0 {
		t.Fatalf("this process is missing among %d", len(before.Procs))
	}
	p := before.Procs[me]
	if p.Parent != os.Getppid() || p.Mem <= 0 || p.Created.After(before.At) || before.At.Sub(p.Created) > time.Hour {
		t.Errorf("this process: %+v (parent %d)", p, os.Getppid())
	}

	// Work for a moment: this process's time and the PC's busy time both grow.
	for end := time.Now().Add(150 * time.Millisecond); time.Now().Before(end); {
	}
	after, err := Read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if after.Busy <= before.Busy {
		t.Errorf("busy time did not grow: %s then %s", before.Busy, after.Busy)
	}
	for _, q := range after.Procs {
		if q.PID == os.Getpid() && (q.CPU <= p.CPU || !q.Created.Equal(p.Created)) {
			t.Errorf("this process after working: %+v, before %+v", q, p)
		}
	}
}

func TestParseStopsAtTheEndOfTheBuffer(t *testing.T) {
	if got := parse(nil); got != nil {
		t.Errorf("an empty buffer: %+v", got)
	}
	if got := parse(make([]byte, 16)); got != nil {
		t.Errorf("a buffer shorter than one record: %+v", got)
	}
}

const recordSize = int(unsafe.Sizeof(windows.SYSTEM_PROCESS_INFORMATION{}))

// put writes one process record at off, as Windows lays the list out, and
// says where the next record starts (0: this is the last).
func put(buf []byte, off, next int, p domain.Proc) {
	rec := (*windows.SYSTEM_PROCESS_INFORMATION)(unsafe.Pointer(&buf[off]))
	rec.NextEntryOffset = uint32(next)
	rec.UniqueProcessID = uintptr(p.PID)
	rec.InheritedFromUniqueProcessID = uintptr(p.Parent)
	ft := windows.NsecToFiletime(p.Created.UnixNano())
	rec.CreateTime = int64(ft.HighDateTime)<<32 | int64(ft.LowDateTime)
	// Windows counts processor time in 100 ns units, split in user and kernel.
	rec.UserTime = int64(p.CPU/100) / 4
	rec.KernelTime = int64(p.CPU/100) - rec.UserTime
	rec.WorkingSetSize = uintptr(p.Mem)
}

var (
	started = time.Date(2026, 11, 12, 9, 30, 0, 0, time.UTC)
	idle    = domain.Proc{PID: 0, Parent: 0, Created: started.Add(-72 * time.Hour), CPU: 3 * time.Hour, Mem: 8 << 10}
	runner  = domain.Proc{PID: 4120, Parent: 812, Created: started, CPU: 90 * time.Second, Mem: 300 << 20}
	job     = domain.Proc{PID: 9001, Parent: 4120, Created: started.Add(5 * time.Minute), CPU: 1500 * time.Millisecond, Mem: 64 << 20}
)

func same(t *testing.T, got, want []domain.Proc) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d processes, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		g, w := got[i], want[i]
		if g.PID != w.PID || g.Parent != w.Parent || !g.Created.Equal(w.Created) || g.CPU != w.CPU || g.Mem != w.Mem {
			t.Errorf("process %d: got %+v, want %+v", i, g, w)
		}
	}
}

// Each record is followed by its threads, so the next one starts further on
// than the record's own size: only NextEntryOffset says where.
func TestParseFollowsEachRecordToTheNext(t *testing.T) {
	gap := recordSize + 3*80
	buf := make([]byte, 3*gap)
	put(buf, 0, gap, idle)
	put(buf, gap, gap, runner)
	put(buf, 2*gap, 0, job)
	same(t, parse(buf), []domain.Proc{idle, runner, job})
}

func TestParseStopsAtARecordThatDoesNotFit(t *testing.T) {
	gap := recordSize + 80
	buf := make([]byte, 2*gap)
	put(buf, 0, gap, runner)
	put(buf, gap, gap, job)
	// The second record says another follows, and the buffer was cut inside it.
	same(t, parse(buf[:gap+recordSize-1]), []domain.Proc{runner})
	// It says another follows where the buffer ends.
	same(t, parse(buf), []domain.Proc{runner, job})
}

// When the list does not fit, Windows says how much it needs: the next call
// has room for that, and the size is kept for the calls that follow.
func TestListAsksAgainWithTheSizeWindowsWants(t *testing.T) {
	listSize.Store(0)
	t.Cleanup(func() { listSize.Store(0) })
	const wanted = 3 << 20
	var sizes []int
	grown := func(buf []byte, needed *uint32) error {
		sizes = append(sizes, len(buf))
		if len(buf) < wanted {
			*needed = wanted
			return windows.STATUS_INFO_LENGTH_MISMATCH
		}
		put(buf, 0, recordSize, runner)
		put(buf, recordSize, 0, job)
		*needed = uint32(2 * recordSize)
		return nil
	}
	got, err := list(grown)
	if err != nil {
		t.Fatal(err)
	}
	same(t, got, []domain.Proc{runner, job})
	if len(sizes) != 2 || sizes[0] != 1<<20 || sizes[1] <= wanted {
		t.Errorf("buffer sizes asked with: %v, want 1 MiB and then more than %d", sizes, wanted)
	}

	sizes = nil
	if _, err := list(grown); err != nil {
		t.Fatal(err)
	}
	if len(sizes) != 1 || sizes[0] <= wanted {
		t.Errorf("the next listing asked with %v, want once with the size that fitted", sizes)
	}
}

func TestListGivesUpWhenTheListKeepsGrowing(t *testing.T) {
	listSize.Store(0)
	t.Cleanup(func() { listSize.Store(0) })
	asked := 0
	_, err := list(func(buf []byte, needed *uint32) error {
		asked++
		*needed = uint32(len(buf)) + 1
		return windows.STATUS_INFO_LENGTH_MISMATCH
	})
	if err == nil || !strings.Contains(err.Error(), "kept growing") {
		t.Errorf("error: %v", err)
	}
	if asked != 8 {
		t.Errorf("asked %d times, want 8", asked)
	}
}

func TestListReportsARefusedCall(t *testing.T) {
	listSize.Store(0)
	asked := 0
	got, err := list(func([]byte, *uint32) error {
		asked++
		return windows.STATUS_ACCESS_DENIED
	})
	if !errors.Is(err, windows.STATUS_ACCESS_DENIED) || !strings.HasPrefix(err.Error(), "list the processes: ") {
		t.Errorf("error: %v", err)
	}
	if got != nil || asked != 1 {
		t.Errorf("got %+v after %d calls, want nothing after one", got, asked)
	}
}
