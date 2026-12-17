package pokecache

import (
	"bytes"
	"testing"
	"time"
)

const interval = 5 * time.Millisecond
const longInterval = 1 * time.Second

func TestAdd(t *testing.T) {
	tests:= map[string]struct {
		cache map[string][]byte
		key string
		val []byte
		want map[string][]byte
		}{
			"empty cache": {
				cache: nil, 
				key:"First", 
				val: []byte("Hello, world"), 
				want: map[string][]byte {
					"First": []byte("Hello, world"),
				},
				
		},
		"one item in cache": {
			cache: map[string][]byte{
					"First": []byte("Hello, world"),
				}, 
			key:"Second", 
			val: []byte("Goodbye, world"), 
			want: map[string][]byte {
				"First": 	[]byte("Hello, world"),
				"Second": 	[]byte("Goodbye, world"),
			},
		},
		"replace item in cache": {
			cache: map[string][]byte{
					"First": []byte("Hello, world"),
			},
			key:"First", 
			val: []byte("Goodbye, world"), 
			want: map[string][]byte {
				"First": []byte("Goodbye, world"),
				},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			c := NewCache(longInterval)
			for key, val := range tc.cache {
				c.mu.Lock()
				entry := cacheEntry {
					createdAt: 	time.Now(),
					val: 		val,
				}
				c.data[key] = entry
				c.mu.Unlock()
			}
			// Execute
			c.Add(tc.key, tc.val)
			// Verify
			c.mu.Lock()
			defer c.mu.Unlock()
			if len(c.data)!= len(tc.want) {
				t.Fatalf("%s: Lengths don't match. Expected: %v, got: %v", name, len(tc.want), len(c.data))
			}
			for wantKey, wantVal := range tc.want {
				entry, ok := c.data[wantKey]
				if !ok {
					t.Fatalf("%s: missing entry; expected: '%v': %v,", name, wantKey, string(wantVal))
				}
				if !bytes.Equal(entry.val, wantVal) {
					t.Fatalf("%s: expected: %v, got: %v", name, string(wantVal), string(entry.val))
				}
			}
		})
	}
}


func TestGet(t *testing.T) {
	tests:= map[string]struct {
		cache map[string][]byte
		key string
		want struct {
			val 	[]byte
			isOk 	bool
		}
	}{
		"empty cache": {
			cache: nil,
			key:"First", 
			want: struct {
				val     []byte
				isOk 	bool
			}{
				val:    nil,
				isOk: 	false,
			},
		},
		"one item ok": {
			cache: map[string][]byte{
					"First": []byte("Hello, world"),
					},
			key:"First", 
			want: struct {
				val     []byte
				isOk 	bool
			}{
				val:    []byte("Hello, world"),
				isOk: 	true,
			},
		},
		"one item not ok": {
			cache: map[string][]byte{
					"First": []byte("Hello, world"),
					},
			key:"Second", 
			want: struct {
				val     []byte
				isOk 	bool
			}{
				val:    nil,
				isOk: 	false,
			},
		},
	}
		
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			c := NewCache(longInterval)
			for key, val := range tc.cache {
				c.Add(key, val)
			}
			// Execute
			got, ok := c.Get(tc.key)
			// Evaluate
			if tc.want.isOk != ok {
				t.Fatalf("expected: %v, got : %v", tc.want.isOk, ok)
			}
			if !bytes.Equal(tc.want.val, got) {
				t.Fatalf("expected: %v, got : %v", string(tc.want.val), string(got))
			}
		})
	}
	
}

func TestReapLoop(t *testing.T) {
	// Setup
	c := NewCache(interval)
	c.Add("First", []byte("LET ME DIE IN PEACE"))
	// Sanity check
	check, ok := c.Get("First")
	if !ok {
		t.Fatalf("Entry prematurely died! %s: %v", "First", check)
	}
	// Execute
	time.Sleep(interval * 2 + 5 * time.Millisecond)
	// Verify
	got, ok := c.Get("First")
	if ok {
		t.Fatalf("Value persisted! %s: %v", "First", got)
	}

}