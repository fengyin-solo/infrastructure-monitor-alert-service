package idgen

import (
	"strings"
	"sync"
	"testing"
)

func TestHex(t *testing.T) {
	id := Hex()
	if len(id) != 16 {
		t.Errorf("expect 16 chars, got %d", len(id))
	}
	for _, c := range id {
		if !strings.ContainsRune("0123456789abcdef", c) {
			t.Errorf("invalid hex char: %c", c)
		}
	}
}

func TestHex_Unique(t *testing.T) {
	ids := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		id := Hex()
		if ids[id] {
			t.Errorf("duplicate id: %s", id)
		}
		ids[id] = true
	}
}

func TestHexN(t *testing.T) {
	id := HexN(4)
	if len(id) != 8 {
		t.Errorf("expect 8 chars for n=4, got %d", len(id))
	}
}

func TestHexN_Zero(t *testing.T) {
	id := HexN(0)
	if len(id) != 16 {
		t.Errorf("expect default 16 chars, got %d", len(id))
	}
}

func TestHexN_Negative(t *testing.T) {
	id := HexN(-1)
	if len(id) != 16 {
		t.Errorf("expect default 16 chars, got %d", len(id))
	}
}

func TestShort(t *testing.T) {
	s := Short()
	if len(s) == 0 {
		t.Errorf("short code empty")
	}
}

func TestShort_Increment(t *testing.T) {
	s1 := Short()
	s2 := Short()
	if s1 == s2 {
		t.Errorf("expect different short codes")
	}
}

func TestShort_Concurrent(t *testing.T) {
	var wg sync.WaitGroup
	codes := make(chan string, 100)
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes <- Short()
		}()
	}
	wg.Wait()
	close(codes)
	set := make(map[string]bool)
	for c := range codes {
		if set[c] {
			t.Errorf("duplicate short code: %s", c)
		}
		set[c] = true
	}
}

func TestShort_Base62Chars(t *testing.T) {
	for i := 0; i < 1000; i++ {
		s := Short()
		for _, c := range s {
			if !strings.ContainsRune(base62Chars, c) {
				t.Errorf("invalid base62 char: %c", c)
			}
		}
	}
}

func TestShort_Length(t *testing.T) {
	for i := 0; i < 100; i++ {
		s := Short()
		if len(s) == 0 {
			t.Errorf("short code empty")
		}
	}
}
