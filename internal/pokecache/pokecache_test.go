package pokecache

import (
	"reflect"
	"testing"
)

func TestAdd(t *testing.T) {
	tests:= map[string]struct {
		cache Cache
		key string
		val []byte
		want Cache
	}{
		"empty cache": {
			cache: NewCache(), 
			key:"First", 
			val: []byte("Hello, world"), 
			want: Cache {
				data: map[string][]byte {
					"First": []byte("Hello, world"),
				},
			},
		},
		"one item in cache": {
			cache: Cache{
				data: map[string][]byte{
					"First": []byte("Hello, world"),
				},
			}, 
			key:"Second", 
			val: []byte("Goodbye, world"), 
			want: Cache {
				data: map[string][]byte {
					"First": []byte("Hello, world"),
					"Second": []byte("Goodbye, world"),
				},
			},
		},
		"replace item in cache": {
			cache: Cache{
				data: map[string][]byte{
					"First": []byte("Hello, world"),
				},
			}, 
			key:"First", 
			val: []byte("Goodbye, world"), 
			want: Cache {
				data: map[string][]byte {
					"First": []byte("Goodbye, world"),
				},
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			// Setup
			c := NewCache()
			c.data = tc.cache.data
			// Execute
			c.Add(tc.key, tc.val)
			// Evaluate
			if len(c.data)!= len(tc.want.data) {
				t.Fatalf("%s: Lengths don't match. Expected: %v, got: %v", name, len(tc.want.data), len(c.data))
			}
			if !reflect.DeepEqual(tc.want.data, c.data) {
				t.Fatalf("%s: expected: %v, got : %v", name, tc.want, c)
			}
		})
	}
}


func TestGet(t *testing.T) {
	tests:= map[string]struct {
		cache Cache
		key string
		val []byte
		want struct {
			val 	[]byte
			isOk 	bool
		}
	}{
		"empty cache": {
			cache: NewCache(),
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
			cache: Cache{
				data: map[string][]byte{
					"First": []byte("Hello, world"),
				}, 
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
			cache: Cache{
				data: map[string][]byte{
					"First": []byte("Hello, world"),
				}, 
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
			c := NewCache()
			c.data = tc.cache.data
			// Execute
			val, ok := c.Get(tc.key)
			// Evaluate
			if !reflect.DeepEqual(tc.want.isOk, ok) {
				t.Fatalf("%s: expected: %v, got : %v", name, tc.want.isOk, ok)
			}
			if !reflect.DeepEqual(tc.want.val, val) {
				t.Fatalf("%s: expected: %v, got : %v", name, tc.want.val, val)
			}
		})
	}
	
}