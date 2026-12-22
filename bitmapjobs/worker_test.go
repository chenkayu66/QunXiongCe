package bitmapjobs

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestWorkIsCoalescedOffCallerAndNotifiesAfterPublication(t *testing.T) {
	w := New(8, 1024)
	gate := make(chan struct{})
	done := make(chan struct{}, 8)
	w.SetNotify(func() { done <- struct{}{} })
	var calls atomic.Int32
	fn := func() (Value, error) {
		calls.Add(1)
		<-gate
		return Value{Bytes: [][]byte{{1, 2, 3, 4}}, Width: 1, Height: 1}, nil
	}
	for i := 0; i < 50; i++ {
		if _, ok := w.Request("same", fn); ok {
			t.Fatal("blocking work ran synchronously")
		}
	}
	close(gate)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker did not publish")
	}
	v, ok := w.Request("same", fn)
	if !ok || v.Width != 1 || calls.Load() != 1 {
		t.Fatalf("ready=%v executions=%d", ok, calls.Load())
	}
}

func TestMemoryPressureEvictsReadyPixelsBeforeNewPublication(t *testing.T) {
	w := New(8, 8)
	done := make(chan struct{}, 4)
	w.SetNotify(func() { done <- struct{}{} })
	for i, n := range []int{4, 8} {
		key := string(rune('a' + i))
		w.Request(key, func() (Value, error) { return Value{Bytes: [][]byte{make([]byte, n)}}, nil })
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("worker did not publish")
		}
		if _, ready := w.Request(key, nil); !ready {
			t.Fatal("new image starved under byte budget")
		}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.used != 8 || len(w.values) != 1 {
		t.Fatalf("cache budget %d/%d", w.used, len(w.values))
	}
}
