/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"reflect"
	"slices"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/hgmtest"
)

// icnCounterFactor maps each counter field ID to a per-link multiplier; the
// fake returns (scope+1)*factor so sums are easy to predict.
var icnCounterFactor = map[int]uint64{
	fiICNLinkPacketTotalTx:   100,
	fiICNLinkPacketTotalRx:   200,
	fiICNLinkPacketErrorTx:   1,
	fiICNLinkPacketErrorRx:   2,
	fiICNLinkThroughputRawTx: 1000,
	fiICNLinkThroughputRawRx: 2000,
}

// valueTypeUnsignedLongLong is HGML_VALUE_TYPE_UNSIGNED_LONG_LONG, the value
// type of the unsigned ICN counters decoded into FieldValueData.UllVal.
const valueTypeUnsignedLongLong = 3

// icnCountersFake builds a device with n present links (0..n-1). The scope-aware
// field query records every scope it is called with and returns deterministic
// per-link values; fields in unsupported report NotSupported on every link.
func icnCountersFake(n int, unsupported map[int]bool, scopes *[]uint32) *hgmtest.Device {
	fd := hgmtest.NewDevice()
	fd.GetIcnLinkStateFunc = func(i uint) (abi.EnableState, abi.Status) {
		if int(i) < n {
			return abi.FeatureEnabled, abi.OK
		}
		return 0, abi.NotSupported
	}
	fd.GetFieldValuesForScopeFunc = func(ids []int, scope uint32) ([]abi.FieldValue, abi.Status) {
		*scopes = append(*scopes, scope)
		out := make([]abi.FieldValue, len(ids))
		for i, id := range ids {
			fv := abi.FieldValue{FieldID: uint32(id), ScopeID: scope}
			if unsupported[id] {
				fv.Return = abi.NotSupported
			} else {
				fv.Return = abi.OK
				fv.ValueType = valueTypeUnsignedLongLong
				fv.Value.UllVal = (uint64(scope) + 1) * icnCounterFactor[id]
			}
			out[i] = fv
		}
		return out, abi.OK
	}
	return fd
}

func TestICNCountersSuccess(t *testing.T) {
	var scopes []uint32
	c, err := composedDevice(t, icnCountersFake(2, nil, &scopes)).ICNCounters()
	if err != nil {
		t.Fatalf("ICNCounters: %v", err)
	}
	want := ICNCounters{
		LinkCount: 2, PacketTotalTx: 300, PacketTotalRx: 600,
		PacketErrorTx: 3, PacketErrorRx: 6, RawThroughputTx: 3000, RawThroughputRx: 6000,
	}
	if !reflect.DeepEqual(c, want) {
		t.Errorf("counters = %+v, want %+v", c, want)
	}
	// Only present links are queried, and scope == link index.
	if !slices.Equal(scopes, []uint32{0, 1}) {
		t.Errorf("scopes queried = %v, want [0 1] (bounded by present links)", scopes)
	}
}

func TestICNCountersNoLinks(t *testing.T) {
	var scopes []uint32
	c, err := composedDevice(t, icnCountersFake(0, nil, &scopes)).ICNCounters()
	if err != nil {
		t.Fatalf("no links should not error: %v", err)
	}
	if c.LinkCount != 0 || c.PacketTotalTx != 0 || len(c.Unsupported) != 0 || len(scopes) != 0 {
		t.Errorf("counters = %+v scopes=%v, want empty", c, scopes)
	}
}

func TestICNCountersUnsupportedField(t *testing.T) {
	var scopes []uint32
	// Raw throughput (140/141) unsupported on every link, like firmware that
	// only implements the packet counters.
	c, err := composedDevice(t, icnCountersFake(2, map[int]bool{
		fiICNLinkThroughputRawTx: true, fiICNLinkThroughputRawRx: true,
	}, &scopes)).ICNCounters()
	if err != nil {
		t.Fatalf("ICNCounters: %v", err)
	}
	if c.PacketTotalTx != 300 || c.RawThroughputTx != 0 {
		t.Errorf("counters = %+v", c)
	}
	if !slices.Equal(c.Unsupported, []string{"RawThroughputTx", "RawThroughputRx"}) {
		t.Errorf("Unsupported = %v, want [RawThroughputTx RawThroughputRx]", c.Unsupported)
	}
}

func TestICNCountersBoundsNeverProbesAbsentLinks(t *testing.T) {
	var scopes []uint32
	// 8 present links; the fake would answer for any scope, so this guards that
	// the product layer never queries beyond the present links (maxLinks=32).
	_, err := composedDevice(t, icnCountersFake(8, nil, &scopes)).ICNCounters()
	if err != nil {
		t.Fatal(err)
	}
	if len(scopes) != 8 {
		t.Fatalf("queried %d scopes, want 8", len(scopes))
	}
	for _, s := range scopes {
		if s >= 8 {
			t.Errorf("queried absent link scope %d", s)
		}
	}
}

func TestICNCountersStateHardError(t *testing.T) {
	fd := hgmtest.NewDevice()
	fd.GetIcnLinkStateFunc = func(i uint) (abi.EnableState, abi.Status) {
		if i == 1 {
			return 0, abi.DeviceLost
		}
		return abi.FeatureEnabled, abi.OK
	}
	_, err := composedDevice(t, fd).ICNCounters()
	if code, ok := StatusOf(err); !ok || code != DeviceLost {
		t.Fatalf("err = %v, want DeviceLost", err)
	}
}

func TestICNCountersSampleHardError(t *testing.T) {
	var scopes []uint32
	fd := icnCountersFake(1, nil, &scopes)
	fd.GetFieldValuesForScopeFunc = func(ids []int, _ uint32) ([]abi.FieldValue, abi.Status) {
		out := make([]abi.FieldValue, len(ids))
		for i, id := range ids {
			out[i] = abi.FieldValue{FieldID: uint32(id), Return: abi.OK}
		}
		out[0].Return = abi.DeviceLost
		return out, abi.OK
	}
	_, err := composedDevice(t, fd).ICNCounters()
	if code, ok := StatusOf(err); !ok || code != DeviceLost {
		t.Fatalf("err = %v, want DeviceLost", err)
	}
}

// TestICNCountersBulkCallOutcomes covers the scoped bulk-call result handling
// that the per-sample tests do not: whole-call degradation (NotSupported,
// FunctionNotFound, InvalidArgument) must list every counter as Unsupported
// without failing; whole-call hard errors (DeviceLost, Uninitialized) must
// propagate; and a failed scope alongside a successful scope must yield partial
// sums with correct Unsupported membership.
func TestICNCountersBulkCallOutcomes(t *testing.T) {
	allNames := []string{
		"PacketTotalTx", "PacketTotalRx", "PacketErrorTx",
		"PacketErrorRx", "RawThroughputTx", "RawThroughputRx",
	}
	// okBulk returns deterministic per-link values: (scope+1)*factor.
	okBulk := func(scope uint32, ids []int) ([]abi.FieldValue, abi.Status) {
		out := make([]abi.FieldValue, len(ids))
		for i, id := range ids {
			out[i] = abi.FieldValue{
				FieldID: uint32(id), ScopeID: scope, Return: abi.OK, ValueType: valueTypeUnsignedLongLong,
				Value: abi.FieldValueData{UllVal: (uint64(scope) + 1) * icnCounterFactor[id]},
			}
		}
		return out, abi.OK
	}
	// wholeCall returns okBulk samples but overrides the overall status.
	wholeCall := func(ret abi.Status) func(uint32, []int) ([]abi.FieldValue, abi.Status) {
		return func(s uint32, ids []int) ([]abi.FieldValue, abi.Status) {
			fvs, _ := okBulk(s, ids)
			return fvs, ret
		}
	}
	cases := []struct {
		name            string
		bulk            func(uint32, []int) ([]abi.FieldValue, abi.Status)
		wantErr         Status
		wantLinkCount   int
		wantPacketTx    uint64
		wantRawTx       uint64
		wantUnsupported []string
	}{
		{"whole_call_not_supported", wholeCall(abi.NotSupported), OK, 2, 0, 0, allNames},
		{"whole_call_function_not_found", wholeCall(abi.FunctionNotFound), OK, 2, 0, 0, allNames},
		{"whole_call_invalid_argument", wholeCall(abi.InvalidArgument), OK, 2, 0, 0, allNames},
		{"whole_call_device_lost", wholeCall(abi.DeviceLost), DeviceLost, 0, 0, 0, nil},
		{"whole_call_uninitialized", wholeCall(abi.Uninitialized), Uninitialized, 0, 0, 0, nil},
		{
			// Link 1 degrades as a whole call; link 0 succeeds. Only link 0
			// contributes, and no field is Unsupported (each succeeded once).
			"failed_scope_alongside_success",
			func(s uint32, ids []int) ([]abi.FieldValue, abi.Status) {
				fvs, _ := okBulk(s, ids)
				if s == 1 {
					return fvs, abi.NotSupported
				}
				return fvs, abi.OK
			},
			OK, 2, 100, 1000, nil,
		},
		{
			// Per-sample mixing: 508 succeeds on link 0 only, 140 on link 1 only.
			// Each field is summed over the links where it succeeds.
			"mixed_per_sample_fields",
			func(s uint32, ids []int) ([]abi.FieldValue, abi.Status) {
				fvs, _ := okBulk(s, ids)
				for i, id := range ids {
					if (s == 0 && id == fiICNLinkThroughputRawTx) || (s == 1 && id == fiICNLinkPacketTotalTx) {
						fvs[i].Return = abi.NotSupported
						fvs[i].Value.UllVal = 0
					}
				}
				return fvs, abi.OK
			},
			OK, 2, 100, 2000, nil,
		},
		{
			// A field unsupported on every link is Unsupported; the rest sum.
			"field_unsupported_on_all_links",
			func(s uint32, ids []int) ([]abi.FieldValue, abi.Status) {
				fvs, _ := okBulk(s, ids)
				for i, id := range ids {
					if id == fiICNLinkPacketTotalTx {
						fvs[i].Return = abi.NotSupported
						fvs[i].Value.UllVal = 0
					}
				}
				return fvs, abi.OK
			},
			OK, 2, 0, 3000, []string{"PacketTotalTx"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fd := hgmtest.NewDevice()
			fd.GetIcnLinkStateFunc = func(i uint) (abi.EnableState, abi.Status) {
				if i < 2 {
					return abi.FeatureEnabled, abi.OK
				}
				return 0, abi.NotSupported
			}
			fd.GetFieldValuesForScopeFunc = func(ids []int, scope uint32) ([]abi.FieldValue, abi.Status) {
				return tc.bulk(scope, ids)
			}
			c, err := composedDevice(t, fd).ICNCounters()
			if tc.wantErr != OK {
				if code, ok := StatusOf(err); !ok || code != tc.wantErr {
					t.Fatalf("err = %v, want status %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if c.LinkCount != tc.wantLinkCount {
				t.Errorf("LinkCount = %d, want %d", c.LinkCount, tc.wantLinkCount)
			}
			if c.PacketTotalTx != tc.wantPacketTx {
				t.Errorf("PacketTotalTx = %d, want %d", c.PacketTotalTx, tc.wantPacketTx)
			}
			if c.RawThroughputTx != tc.wantRawTx {
				t.Errorf("RawThroughputTx = %d, want %d", c.RawThroughputTx, tc.wantRawTx)
			}
			if !slices.Equal(c.Unsupported, tc.wantUnsupported) {
				t.Errorf("Unsupported = %v, want %v", c.Unsupported, tc.wantUnsupported)
			}
		})
	}
}

// TestICNCountersPerSampleDegradable covers each degradable per-sample status
// (NotSupported, FunctionNotFound, InvalidArgument) on every link: the field is
// listed in Unsupported and left at zero, while the call still succeeds.
func TestICNCountersPerSampleDegradable(t *testing.T) {
	for _, ret := range []abi.Status{abi.NotSupported, abi.FunctionNotFound, abi.InvalidArgument} {
		t.Run(ret.String(), func(t *testing.T) {
			var scopes []uint32
			fd := icnCountersFake(2, nil, &scopes)
			fd.GetFieldValuesForScopeFunc = func(ids []int, scope uint32) ([]abi.FieldValue, abi.Status) {
				out := make([]abi.FieldValue, len(ids))
				for i, id := range ids {
					out[i] = abi.FieldValue{FieldID: uint32(id), ScopeID: scope, Return: abi.OK, ValueType: valueTypeUnsignedLongLong,
						Value: abi.FieldValueData{UllVal: (uint64(scope) + 1) * icnCounterFactor[id]}}
					if id == fiICNLinkPacketTotalTx {
						out[i].Return = ret
						out[i].Value.UllVal = 0
					}
				}
				return out, abi.OK
			}
			c, err := composedDevice(t, fd).ICNCounters()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if c.PacketTotalTx != 0 || !slices.Equal(c.Unsupported, []string{"PacketTotalTx"}) {
				t.Errorf("counters = %+v, want PacketTotalTx 0 and Unsupported [PacketTotalTx]", c)
			}
		})
	}
}

// TestICNCountersStateInvalidArgumentAbsent covers the presence rule treating an
// InvalidArgument link-state result as an absent index (like NotSupported).
func TestICNCountersStateInvalidArgumentAbsent(t *testing.T) {
	var scopes []uint32
	fd := icnCountersFake(2, nil, &scopes)
	fd.GetIcnLinkStateFunc = func(i uint) (abi.EnableState, abi.Status) {
		if i < 2 {
			return abi.FeatureEnabled, abi.OK
		}
		return 0, abi.InvalidArgument
	}
	c, err := composedDevice(t, fd).ICNCounters()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.LinkCount != 2 || len(scopes) != 2 {
		t.Errorf("LinkCount = %d, scopes = %v, want 2 present links", c.LinkCount, scopes)
	}
}

// TestICNCountersLengthMismatch guards the defensive check that a bulk result
// whose length differs from the requested field count is rejected rather than
// silently mis-indexed.
func TestICNCountersLengthMismatch(t *testing.T) {
	var scopes []uint32
	fd := icnCountersFake(1, nil, &scopes)
	fd.GetFieldValuesForScopeFunc = func(ids []int, _ uint32) ([]abi.FieldValue, abi.Status) {
		return []abi.FieldValue{{FieldID: uint32(ids[0]), Return: abi.OK}}, abi.OK
	}
	_, err := composedDevice(t, fd).ICNCounters()
	if code, ok := StatusOf(err); !ok || code != InvalidArgument {
		t.Fatalf("err = %v, want InvalidArgument", err)
	}
}
