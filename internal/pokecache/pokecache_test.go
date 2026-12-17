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
			val: []byte("hello, world"), 
			want: Cache {
				data: map[string][]byte {
					"First": []byte("hello, world"),
				},
			},
		},
		"one item in cache": {
			cache: Cache{
				data: map[string][]byte{
					"First": []byte("hello, world"),
				},
			}, 
			key:"Second", 
			val: []byte("Goodbye, world"), 
			want: Cache {
				data: map[string][]byte {
					"First": []byte("hello, world"),
					"Second": []byte("Goodbye, world"),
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

}