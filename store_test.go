package store

import (
	"strconv"
	"sync"
	"testing"
)

func TestConcurrentAccess(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup

	const numGoroutines = 200
	const numKeys = 10 

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := "key" + strconv.Itoa(id%numKeys)
			s.Set(key, strconv.Itoa(id))
			s.Get(key)
			if id%5 == 0 {
				s.Delete(key)
			}
		}(i)
	}

	wg.Wait()

	for i := 0; i < numKeys; i++ {
		key := "key" + strconv.Itoa(i)
		value, ok := s.Get(key)
		t.Logf("key=%s value=%q present=%v", key, value, ok)
	}
}

func TestDeleteThenGet(t *testing.T) {
	s := NewStore()
	s.Set("x", "1")

	if value, ok := s.Get("x"); !ok || value != "1" {
		t.Fatalf("expected x=1, got value=%q ok=%v", value, ok)
	}

	s.Delete("x")

	if value, ok := s.Get("x"); ok {
		t.Errorf("expected x to be gone after Delete, got value=%q ok=%v", value, ok)
	}
}

func TestDeleteMissingKey(t *testing.T) {
	s := NewStore()
	s.Delete("never-existed") 
}
