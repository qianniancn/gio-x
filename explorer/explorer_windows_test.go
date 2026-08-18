// SPDX-License-Identifier: Unlicense OR MIT

//go:build windows

package explorer

import (
	"testing"
	"unicode/utf16"
	"unsafe"
)

func TestBuildFilter(t *testing.T) {
	want := utf16.Encode([]rune("*.GO;*.TXT\x00*.GO;*.TXT\x00\x00"))
	got := unsafe.Slice(buildFilter([]string{".go", ".txt"}), len(want))
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("filter[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}
