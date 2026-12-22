package bitmapjobs

import (
	"sync"
	"time"
)

type Value struct {
	Bytes         [][]byte
	Width, Height int
}
type entry struct {
	value    Value
	ready    bool
	failed   time.Time
	sequence uint64
}
type job struct {
	key string
	fn  func() (Value, error)
}
type Worker struct {
	mu                   sync.Mutex
	values               map[string]*entry
	queue                chan job
	notify               func()
	sequence             uint64
	maxEntries, maxBytes int
	used                 int
}

func New(entries, bytes int) *Worker {
	w := &Worker{values: map[string]*entry{}, queue: make(chan job, 16), maxEntries: entries, maxBytes: bytes}
	go w.run()
	return w
}
func (w *Worker) SetNotify(f func()) { w.mu.Lock(); w.notify = f; w.mu.Unlock() }
func (w *Worker) Request(key string, fn func() (Value, error)) (Value, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if e := w.values[key]; e != nil {
		if e.ready {
			return e.value, true
		}
		if e.failed.IsZero() || time.Since(e.failed) < 2*time.Second {
			return Value{}, false
		}
		delete(w.values, key)
	}
	if len(w.values) >= w.maxEntries {
		old := ""
		seq := ^uint64(0)
		for k, e := range w.values {
			if (e.ready || !e.failed.IsZero()) && e.sequence < seq {
				old, seq = k, e.sequence
			}
		}
		if old == "" {
			return Value{}, false
		}
		for _, b := range w.values[old].value.Bytes {
			w.used -= len(b)
		}
		delete(w.values, old)
	}
	select {
	case w.queue <- job{key, fn}:
		w.sequence++
		w.values[key] = &entry{sequence: w.sequence}
	default:
	}
	return Value{}, false
}
func (w *Worker) run() {
	for j := range w.queue {
		v, err := j.fn()
		n := 0
		for _, b := range v.Bytes {
			n += len(b)
		}
		w.mu.Lock()
		e := w.values[j.key]
		if e != nil {
			for err == nil && n > 0 && n <= w.maxBytes && w.used+n > w.maxBytes {
				old, seq := "", ^uint64(0)
				for key, candidate := range w.values {
					if key != j.key && candidate.ready && candidate.sequence < seq {
						old, seq = key, candidate.sequence
					}
				}
				if old == "" {
					break
				}
				for _, data := range w.values[old].value.Bytes {
					w.used -= len(data)
				}
				delete(w.values, old)
			}
			if err == nil && n > 0 && n <= w.maxBytes && w.used+n <= w.maxBytes {
				e.value, e.ready = v, true
				w.used += n
			} else {
				e.failed = time.Now()
			}
		}
		f := w.notify
		w.mu.Unlock()
		if f != nil {
			f()
		}
	}
}
