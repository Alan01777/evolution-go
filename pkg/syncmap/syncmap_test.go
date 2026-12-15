package syncmap

import (
	"strconv"
	"sync"
	"testing"
)

func TestMapStoresLooksUpAndDeletes(t *testing.T) {
	m := New[int]()

	if got := m.Get("missing"); got != 0 {
		t.Fatalf("Get on a missing key = %d, want the zero value", got)
	}

	m.Set("a", 1)
	if value, ok := m.Lookup("a"); !ok || value != 1 {
		t.Fatalf("Lookup(a) = %d, %v; want 1, true", value, ok)
	}

	m.Delete("a")
	if _, ok := m.Lookup("a"); ok {
		t.Fatal("Lookup(a) found a deleted key")
	}
}

// Run with -race: concurrent readers and writers must not race. With a plain
// map this pattern aborts the process with "concurrent map read and map write".
func TestMapIsSafeForConcurrentUse(t *testing.T) {
	m := New[chan bool]()
	var wg sync.WaitGroup

	for worker := 0; worker < 8; worker++ {
		wg.Add(2)
		go func(worker int) {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				key := strconv.Itoa((worker + i) % 4)
				m.Set(key, make(chan bool))
				m.Delete(key)
			}
		}(worker)
		go func(worker int) {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				key := strconv.Itoa((worker + i) % 4)
				_ = m.Get(key)
				_, _ = m.Lookup(key)
			}
		}(worker)
	}

	wg.Wait()
}
