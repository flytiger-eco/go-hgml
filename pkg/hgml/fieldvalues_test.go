/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"math"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/hgmtest"
)

func TestFieldValuesPerSampleReturn(t *testing.T) {
	fd := hgmtest.NewDevice()
	fd.GetFieldValuesFunc = func(ids []int) ([]abi.FieldValue, abi.Status) {
		return []abi.FieldValue{
			{FieldID: uint32(ids[0]), Return: abi.OK, Value: abi.FieldValueData{UllVal: 42}},
			{FieldID: uint32(ids[1]), Return: abi.NotSupported},
		}, abi.OK
	}
	got, err := composedDevice(t, fd).FieldValues([]int{508, 138})
	if err != nil {
		t.Fatalf("overall error should be nil when call OK: %v", err)
	}
	if len(got) != 2 || got[0].Return != abi.OK || got[0].Value.UllVal != 42 {
		t.Fatalf("sample 0 = %+v", got[0])
	}
	if got[1].Return != abi.NotSupported {
		t.Errorf("sample 1 Return = %v, want NotSupported (per-sample status preserved)", got[1].Return)
	}
}

func TestFieldValuesEmpty(t *testing.T) {
	fd := hgmtest.NewDevice()
	fd.GetFieldValuesFunc = func(ids []int) ([]abi.FieldValue, abi.Status) {
		if len(ids) != 0 {
			t.Errorf("expected empty ids, got %v", ids)
		}
		return nil, abi.OK
	}
	got, err := composedDevice(t, fd).FieldValues(nil)
	if err != nil || got != nil {
		t.Fatalf("empty = (%v, %v), want (nil, nil)", got, err)
	}
}

func TestFieldValuesOverallError(t *testing.T) {
	fd := hgmtest.NewDevice()
	fd.GetFieldValuesFunc = func([]int) ([]abi.FieldValue, abi.Status) { return nil, abi.DeviceLost }
	_, err := composedDevice(t, fd).FieldValues([]int{508})
	if code, ok := StatusOf(err); !ok || code != DeviceLost {
		t.Fatalf("err = %v, want DeviceLost", err)
	}
}

// TestFieldValuesForScopeWidth guards that the scope ID reaches the raw seam as
// a uint32 without truncation, including math.MaxUint32.
func TestFieldValuesForScopeWidth(t *testing.T) {
	for _, scope := range []uint32{0, 7, 31, math.MaxUint32} {
		var got uint32
		fd := hgmtest.NewDevice()
		fd.GetFieldValuesForScopeFunc = func(ids []int, s uint32) ([]abi.FieldValue, abi.Status) {
			got = s
			return []abi.FieldValue{{FieldID: uint32(ids[0]), ScopeID: s, Return: abi.OK}}, abi.OK
		}
		fvs, err := composedDevice(t, fd).FieldValuesForScope([]int{508}, scope)
		if err != nil {
			t.Fatalf("scope %d: %v", scope, err)
		}
		if got != scope {
			t.Errorf("scope %d reached seam as %d (truncation)", scope, got)
		}
		if fvs[0].ScopeID != scope {
			t.Errorf("sample ScopeID = %d, want %d", fvs[0].ScopeID, scope)
		}
	}
}

func TestFieldValuesForScopeError(t *testing.T) {
	fd := hgmtest.NewDevice()
	fd.GetFieldValuesForScopeFunc = func([]int, uint32) ([]abi.FieldValue, abi.Status) {
		return nil, abi.InvalidArgument
	}
	_, err := composedDevice(t, fd).FieldValuesForScope([]int{508}, 3)
	if code, ok := StatusOf(err); !ok || code != InvalidArgument {
		t.Fatalf("err = %v, want InvalidArgument", err)
	}
}

func TestFieldValuesForScopeEmpty(t *testing.T) {
	fd := hgmtest.NewDevice()
	fd.GetFieldValuesForScopeFunc = func(ids []int, _ uint32) ([]abi.FieldValue, abi.Status) {
		if len(ids) != 0 {
			t.Errorf("expected empty ids, got %v", ids)
		}
		return nil, abi.OK
	}
	got, err := composedDevice(t, fd).FieldValuesForScope(nil, 3)
	if err != nil || got != nil {
		t.Fatalf("empty = (%v, %v), want (nil, nil)", got, err)
	}
}

func TestFieldValuesForScopePerSampleReturn(t *testing.T) {
	fd := hgmtest.NewDevice()
	fd.GetFieldValuesForScopeFunc = func(ids []int, s uint32) ([]abi.FieldValue, abi.Status) {
		return []abi.FieldValue{
			{FieldID: uint32(ids[0]), ScopeID: s, Return: abi.OK, Value: abi.FieldValueData{UllVal: 7}},
			{FieldID: uint32(ids[1]), ScopeID: s, Return: abi.NotSupported},
		}, abi.OK
	}
	got, err := composedDevice(t, fd).FieldValuesForScope([]int{508, 138}, 2)
	if err != nil {
		t.Fatalf("overall error should be nil when call OK: %v", err)
	}
	if len(got) != 2 || got[0].Return != abi.OK || got[0].Value.UllVal != 7 {
		t.Fatalf("sample 0 = %+v", got[0])
	}
	if got[1].Return != abi.NotSupported {
		t.Errorf("sample 1 Return = %v, want NotSupported (per-sample status preserved)", got[1].Return)
	}
}
