/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgmtest

import "github.com/flytiger-eco/go-hgml/abi"

// Slice is a function-field test double for abi.Slice (a MIG GPU
// instance). Each FooFunc field supplies the implementation of method Foo; a
// nil field panics with a message naming the field. The zero value is ready
// to use: every method panics until its field is set.
type Slice struct {
	HandleFunc                              func() abi.SliceHandle
	GetInfoFunc                             func() (abi.GpuInstanceInfo, abi.Status)
	DestroyFunc                             func() abi.Status
	GetComputeInstanceProfileInfoFunc       func(uint, uint) (abi.ComputeInstanceProfileInfo, abi.Status)
	GetComputeInstanceRemainingCapacityFunc func(uint) (uint, abi.Status)
	CreateComputeInstanceFunc               func(uint) (abi.ComputeSlice, abi.Status)
	GetComputeInstancesFunc                 func(uint) ([]abi.ComputeSlice, abi.Status)
	GetComputeInstanceByIDFunc              func(uint) (abi.ComputeSlice, abi.Status)
}

// Compile-time interface compliance check.
var _ abi.Slice = (*Slice)(nil)

// NewSlice returns a Slice whose Handle returns the nonzero fake handle 1.
// All other fields are nil and panic when called.
func NewSlice() *Slice {
	return &Slice{HandleFunc: func() abi.SliceHandle { return 1 }}
}

// Handle delegates to HandleFunc.
func (s *Slice) Handle() abi.SliceHandle {
	if s.HandleFunc == nil {
		panic("hgmtest: Slice.HandleFunc not set")
	}
	return s.HandleFunc()
}

// GetInfo delegates to GetInfoFunc.
func (s *Slice) GetInfo() (abi.GpuInstanceInfo, abi.Status) {
	if s.GetInfoFunc == nil {
		panic("hgmtest: Slice.GetInfoFunc not set")
	}
	return s.GetInfoFunc()
}

// Destroy delegates to DestroyFunc.
func (s *Slice) Destroy() abi.Status {
	if s.DestroyFunc == nil {
		panic("hgmtest: Slice.DestroyFunc not set")
	}
	return s.DestroyFunc()
}

// GetComputeInstanceProfileInfo delegates to GetComputeInstanceProfileInfoFunc.
func (s *Slice) GetComputeInstanceProfileInfo(profile uint, engProfile uint) (abi.ComputeInstanceProfileInfo, abi.Status) {
	if s.GetComputeInstanceProfileInfoFunc == nil {
		panic("hgmtest: Slice.GetComputeInstanceProfileInfoFunc not set")
	}
	return s.GetComputeInstanceProfileInfoFunc(profile, engProfile)
}

// GetComputeInstanceRemainingCapacity delegates to GetComputeInstanceRemainingCapacityFunc.
func (s *Slice) GetComputeInstanceRemainingCapacity(profileID uint) (uint, abi.Status) {
	if s.GetComputeInstanceRemainingCapacityFunc == nil {
		panic("hgmtest: Slice.GetComputeInstanceRemainingCapacityFunc not set")
	}
	return s.GetComputeInstanceRemainingCapacityFunc(profileID)
}

// CreateComputeInstance delegates to CreateComputeInstanceFunc.
func (s *Slice) CreateComputeInstance(profileID uint) (abi.ComputeSlice, abi.Status) {
	if s.CreateComputeInstanceFunc == nil {
		panic("hgmtest: Slice.CreateComputeInstanceFunc not set")
	}
	return s.CreateComputeInstanceFunc(profileID)
}

// GetComputeInstances delegates to GetComputeInstancesFunc.
func (s *Slice) GetComputeInstances(profileID uint) ([]abi.ComputeSlice, abi.Status) {
	if s.GetComputeInstancesFunc == nil {
		panic("hgmtest: Slice.GetComputeInstancesFunc not set")
	}
	return s.GetComputeInstancesFunc(profileID)
}

// GetComputeInstanceByID delegates to GetComputeInstanceByIDFunc.
func (s *Slice) GetComputeInstanceByID(id uint) (abi.ComputeSlice, abi.Status) {
	if s.GetComputeInstanceByIDFunc == nil {
		panic("hgmtest: Slice.GetComputeInstanceByIDFunc not set")
	}
	return s.GetComputeInstanceByIDFunc(id)
}

// ComputeSlice is a function-field test double for abi.ComputeSlice (a
// MIG compute instance). Each FooFunc field supplies the implementation of
// method Foo; a nil field panics with a message naming the field. The zero
// value is ready to use: every method panics until its field is set.
type ComputeSlice struct {
	HandleFunc  func() abi.ComputeSliceHandle
	GetInfoFunc func() (abi.ComputeInstanceInfo, abi.Status)
	DestroyFunc func() abi.Status
}

// Compile-time interface compliance check.
var _ abi.ComputeSlice = (*ComputeSlice)(nil)

// NewComputeSlice returns a ComputeSlice whose Handle returns the nonzero
// fake handle 1. All other fields are nil and panic when called.
func NewComputeSlice() *ComputeSlice {
	return &ComputeSlice{HandleFunc: func() abi.ComputeSliceHandle { return 1 }}
}

// Handle delegates to HandleFunc.
func (cs *ComputeSlice) Handle() abi.ComputeSliceHandle {
	if cs.HandleFunc == nil {
		panic("hgmtest: ComputeSlice.HandleFunc not set")
	}
	return cs.HandleFunc()
}

// GetInfo delegates to GetInfoFunc.
func (cs *ComputeSlice) GetInfo() (abi.ComputeInstanceInfo, abi.Status) {
	if cs.GetInfoFunc == nil {
		panic("hgmtest: ComputeSlice.GetInfoFunc not set")
	}
	return cs.GetInfoFunc()
}

// Destroy delegates to DestroyFunc.
func (cs *ComputeSlice) Destroy() abi.Status {
	if cs.DestroyFunc == nil {
		panic("hgmtest: ComputeSlice.DestroyFunc not set")
	}
	return cs.DestroyFunc()
}
