package host

import "testing"

func TestAtLeast(t *testing.T) {
	for _, test := range []struct {
		text   string
		wanted []int
		ok     bool
	}{
		{"cmake version 4.0.1", []int{3, 25}, true},
		{"3.24.9", []int{3, 25}, false},
		{"cargo 1.100.1 (abc)", []int{1, 100, 1}, true},
		{"cargo 1.100.0 (abc)", []int{1, 100, 1}, false},
		{"1.101", []int{1, 100, 1}, true},
		{"v24.0.0", []int{24}, true},
		{"v9.99.0", []int{24}, false},
		{"none", []int{1}, false},
	} {
		if found, ok := AtLeast(test.text, test.wanted...); ok != test.ok {
			t.Errorf("%q >= %v: %s, %v", test.text, test.wanted, found, ok)
		}
	}
}
