/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package host

import "testing"

func TestParseCPUList(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    []int
		wantErr bool
	}{
		{name: "empty", in: "", want: nil},
		{name: "whitespace only", in: "  \n", want: nil},
		{name: "single", in: "4", want: []int{4}},
		{name: "range", in: "0-2", want: []int{0, 1, 2}},
		{name: "mixed", in: "0-1,4-5", want: []int{0, 1, 4, 5}},
		{name: "spaces around parts", in: " 0-1 , 3 \n", want: []int{0, 1, 3}},
		{name: "single element range", in: "7-7", want: []int{7}},
		{name: "reversed range", in: "2-1", wantErr: true},
		{name: "negative cpu", in: "-1", wantErr: true},
		{name: "negative range start", in: "-2-3", wantErr: true},
		{name: "missing end", in: "1-", wantErr: true},
		{name: "missing start", in: "-1-3", wantErr: true},
		{name: "not a number", in: "x", wantErr: true},
		{name: "empty part", in: "0,,2", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCPUList(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseCPUList(%q) = %v, want error", tt.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseCPUList(%q): %v", tt.in, err)
			}
			if !equalInts(got, tt.want) {
				t.Errorf("ParseCPUList(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestDecodeAffinityMask(t *testing.T) {
	tests := []struct {
		name string
		mask []uint64
		want []int
	}{
		{name: "nil mask", mask: nil, want: nil},
		{name: "empty words", mask: []uint64{0, 0}, want: nil},
		{name: "single word", mask: []uint64{0b1010}, want: []int{1, 3}},
		{name: "word boundary", mask: []uint64{1, 1}, want: []int{0, 64}},
		{name: "second word only", mask: []uint64{0, 0b11}, want: []int{64, 65}},
		{name: "high bit", mask: []uint64{1 << 63}, want: []int{63}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DecodeAffinityMask(tt.mask)
			if !equalInts(got, tt.want) {
				t.Errorf("DecodeAffinityMask(%v) = %v, want %v", tt.mask, got, tt.want)
			}
		})
	}
}

func TestDecodeAffinityMaskFullWord(t *testing.T) {
	got := DecodeAffinityMask([]uint64{^uint64(0)})
	if len(got) != 64 {
		t.Fatalf("len = %d, want 64", len(got))
	}
	for i, cpu := range got {
		if cpu != i {
			t.Fatalf("got[%d] = %d, want %d", i, cpu, i)
		}
	}
}

// TestDecodeAffinityMaskRoundTrip checks that a mask built from a CPU list
// decodes back to the same list, the property the product relies on when it
// sizes an affinity buffer with HostCPUCount and reads it back.
func TestDecodeAffinityMaskRoundTrip(t *testing.T) {
	cpus := []int{0, 1, 5, 63, 64, 65, 127, 130}
	words := make([]uint64, (130+63)/64+1)
	for _, c := range cpus {
		words[c/64] |= 1 << (c % 64)
	}
	if got := DecodeAffinityMask(words); !equalInts(got, cpus) {
		t.Errorf("round trip = %v, want %v", got, cpus)
	}
}
