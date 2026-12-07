/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"fmt"

	"github.com/flytiger-eco/go-hgml/abi"
)

// MIGMode returns the current and pending MIG mode (hgmlDeviceGetMigMode). The
// pending mode takes effect after the activation reported by SetMIGMode.
func (d *Device) MIGMode() (current, pending MIGMode, err error) {
	if err := d.check(); err != nil {
		return MIGDisabled, MIGDisabled, err
	}
	c, p, ret := d.raw.GetMigMode()
	return MIGMode(c), MIGMode(p), wrap("MIGMode", d.label, ret)
}

// SetMIGMode enables or disables MIG (hgmlDeviceSetMigMode). It returns the
// activation status (OK when the change took effect immediately, otherwise a
// code such as ResetRequired) alongside the call error. A nil err with a non-OK
// activation means the request was accepted but is deferred.
func (d *Device) SetMIGMode(mode MIGMode) (activation Status, err error) {
	if err := d.check(); err != nil {
		return Unknown, err
	}
	activation, ret := d.raw.SetMigMode(uint(mode))
	return activation, wrap("SetMIGMode", d.label, ret)
}

// MaxSlices returns the maximum number of MIG slices (MIG devices) the device
// supports (hgmlDeviceGetMaxMigDeviceCount).
func (d *Device) MaxSlices() (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetMaxMigDeviceCount()
	return v, wrap("MaxSlices", d.label, ret)
}

// CreateSlice creates a MIG slice (GPU instance) of the given profile
// (hgmlDeviceCreateGpuInstance). It returns a nil Slice on any non-OK status.
func (d *Device) CreateSlice(profile SliceProfile) (*Slice, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	raw, ret := d.raw.CreateGpuInstance(uint(profile))
	if ret != OK {
		return nil, wrap("CreateSlice", d.label, ret)
	}
	return d.slice(raw, fmt.Sprintf("slice profile %d", profile)), nil
}

// CreateSliceWithPlacement creates a MIG slice at a specific placement
// (hgmlDeviceCreateGpuInstanceWithPlacement). It returns a nil Slice on any
// non-OK status.
func (d *Device) CreateSliceWithPlacement(profile SliceProfile, placement SlicePlacement) (*Slice, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	raw, ret := d.raw.CreateGpuInstanceWithPlacement(uint(profile), placement)
	if ret != OK {
		return nil, wrap("CreateSliceWithPlacement", d.label, ret)
	}
	return d.slice(raw, fmt.Sprintf("slice profile %d", profile)), nil
}

// Slices returns the MIG slices of the given concrete profile
// (hgmlDeviceGetGpuInstances). There is no wildcard profile.
func (d *Device) Slices(profile SliceProfile) ([]*Slice, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	raws, ret := d.raw.GetGpuInstances(uint(profile))
	if ret != OK {
		return nil, wrap("Slices", d.label, ret)
	}
	out := make([]*Slice, 0, len(raws))
	for i, raw := range raws {
		out = append(out, d.slice(raw, fmt.Sprintf("profile %d slice %d", profile, i)))
	}
	return out, nil
}

// Slice returns the MIG slice with the given ID (hgmlDeviceGetGpuInstanceById).
// It returns a nil Slice on any non-OK status.
func (d *Device) Slice(id uint) (*Slice, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	raw, ret := d.raw.GetGpuInstanceByID(id)
	if ret != OK {
		return nil, wrap("Slice", d.label, ret)
	}
	return d.slice(raw, fmt.Sprintf("slice %d", id)), nil
}

// SliceProfileInfo describes a MIG slice profile
// (hgmlDeviceGetGpuInstanceProfileInfo).
func (d *Device) SliceProfileInfo(profile SliceProfile) (SliceProfileInfo, error) {
	if err := d.check(); err != nil {
		return SliceProfileInfo{}, err
	}
	v, ret := d.raw.GetGpuInstanceProfileInfo(uint(profile))
	return v, wrap("SliceProfileInfo", d.label, ret)
}

// SliceRemainingCapacity returns how many slices of the given profile can still
// be created (hgmlDeviceGetGpuInstanceRemainingCapacity).
func (d *Device) SliceRemainingCapacity(profile SliceProfile) (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetGpuInstanceRemainingCapacity(uint(profile))
	return v, wrap("SliceRemainingCapacity", d.label, ret)
}

// IsMIGDevice reports whether this handle refers to a MIG device rather than a
// whole card (hgmlDeviceIsMigDeviceHandle).
func (d *Device) IsMIGDevice() (bool, error) {
	if err := d.check(); err != nil {
		return false, err
	}
	v, ret := d.raw.IsMigDeviceHandle()
	return v, wrap("IsMIGDevice", d.label, ret)
}

// MIGDevice returns the MIG device at the given index
// (hgmlDeviceGetMigDeviceHandleByIndex). It returns a nil Device on any non-OK
// status.
func (d *Device) MIGDevice(index uint) (*Device, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	raw, ret := d.raw.GetMigDeviceHandleByIndex(index)
	if ret != OK {
		return nil, wrap("MIGDevice", d.label, ret)
	}
	return d.device(raw, fmt.Sprintf("%s MIG %d", d.label, index)), nil
}

// ParentDevice returns the parent physical device of a MIG device
// (hgmlDeviceGetDeviceHandleFromMigDeviceHandle). It returns a nil Device on any
// non-OK status.
func (d *Device) ParentDevice() (*Device, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	raw, ret := d.raw.GetDeviceHandleFromMigDeviceHandle()
	if ret != OK {
		return nil, wrap("ParentDevice", d.label, ret)
	}
	return d.device(raw, "parent of "+d.label), nil
}

// SliceID returns the MIG slice (GPU instance) ID of a MIG device handle
// (hgmlDeviceGetGpuInstanceId).
func (d *Device) SliceID() (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetGpuInstanceID()
	return v, wrap("SliceID", d.label, ret)
}

// ComputeSliceID returns the MIG compute-slice (compute instance) ID of a MIG
// device handle (hgmlDeviceGetComputeInstanceId).
func (d *Device) ComputeSliceID() (uint, error) {
	if err := d.check(); err != nil {
		return 0, err
	}
	v, ret := d.raw.GetComputeInstanceID()
	return v, wrap("ComputeSliceID", d.label, ret)
}

// slice wraps a raw MIG slice handle sharing this Device's session.
func (d *Device) slice(raw abi.Slice, label string) *Slice {
	return &Slice{handle: d.handle, raw: raw, label: label}
}

// Slice is a handle to a MIG slice (GPU instance, C hgmlGpuInstance_t). Obtain
// one from Device.CreateSlice, Device.Slices or Device.Slice. It is safe for
// concurrent use; after the final Library.Close its methods return
// ErrNotInitialized.
type Slice struct {
	handle
	raw   abi.Slice
	label string
}

// Info describes the MIG slice (hgmlGpuInstanceGetInfo).
func (s *Slice) Info() (SliceInfo, error) {
	if err := s.check(); err != nil {
		return SliceInfo{}, err
	}
	v, ret := s.raw.GetInfo()
	return v, wrap("Slice.Info", s.label, ret)
}

// Destroy destroys the MIG slice (hgmlGpuInstanceDestroy).
func (s *Slice) Destroy() error {
	if err := s.check(); err != nil {
		return err
	}
	return wrap("Slice.Destroy", s.label, s.raw.Destroy())
}

// ComputeSliceProfileInfo describes a compute-slice profile within this slice
// (hgmlGpuInstanceGetComputeInstanceProfileInfo).
func (s *Slice) ComputeSliceProfileInfo(profile ComputeSliceProfile, engProfile uint) (ComputeSliceProfileInfo, error) {
	if err := s.check(); err != nil {
		return ComputeSliceProfileInfo{}, err
	}
	v, ret := s.raw.GetComputeInstanceProfileInfo(uint(profile), engProfile)
	return v, wrap("Slice.ComputeSliceProfileInfo", s.label, ret)
}

// ComputeSliceRemainingCapacity returns how many compute slices of the given
// profile can still be created within this slice
// (hgmlGpuInstanceGetComputeInstanceRemainingCapacity).
func (s *Slice) ComputeSliceRemainingCapacity(profile ComputeSliceProfile) (uint, error) {
	if err := s.check(); err != nil {
		return 0, err
	}
	v, ret := s.raw.GetComputeInstanceRemainingCapacity(uint(profile))
	return v, wrap("Slice.ComputeSliceRemainingCapacity", s.label, ret)
}

// CreateComputeSlice creates a compute slice of the given profile within this
// slice (hgmlGpuInstanceCreateComputeInstance). It returns a nil ComputeSlice on
// any non-OK status.
func (s *Slice) CreateComputeSlice(profile ComputeSliceProfile) (*ComputeSlice, error) {
	if err := s.check(); err != nil {
		return nil, err
	}
	raw, ret := s.raw.CreateComputeInstance(uint(profile))
	if ret != OK {
		return nil, wrap("Slice.CreateComputeSlice", s.label, ret)
	}
	return s.computeSlice(raw, fmt.Sprintf("%s compute slice profile %d", s.label, profile)), nil
}

// ComputeSlices returns the compute slices of the given profile within this
// slice (hgmlGpuInstanceGetComputeInstances).
func (s *Slice) ComputeSlices(profile ComputeSliceProfile) ([]*ComputeSlice, error) {
	if err := s.check(); err != nil {
		return nil, err
	}
	raws, ret := s.raw.GetComputeInstances(uint(profile))
	if ret != OK {
		return nil, wrap("Slice.ComputeSlices", s.label, ret)
	}
	out := make([]*ComputeSlice, 0, len(raws))
	for i, raw := range raws {
		out = append(out, s.computeSlice(raw, fmt.Sprintf("%s compute slice %d", s.label, i)))
	}
	return out, nil
}

// ComputeSlice returns the compute slice with the given ID within this slice
// (hgmlGpuInstanceGetComputeInstanceById). It returns a nil ComputeSlice on any
// non-OK status.
func (s *Slice) ComputeSlice(id uint) (*ComputeSlice, error) {
	if err := s.check(); err != nil {
		return nil, err
	}
	raw, ret := s.raw.GetComputeInstanceByID(id)
	if ret != OK {
		return nil, wrap("Slice.ComputeSlice", s.label, ret)
	}
	return s.computeSlice(raw, fmt.Sprintf("%s compute slice %d", s.label, id)), nil
}

// computeSlice wraps a raw compute-slice handle sharing this Slice's session.
func (s *Slice) computeSlice(raw abi.ComputeSlice, label string) *ComputeSlice {
	return &ComputeSlice{handle: s.handle, raw: raw, label: label}
}

// ComputeSlice is a handle to a MIG compute slice (compute instance, C
// hgmlComputeInstance_t). Obtain one from Slice.CreateComputeSlice,
// Slice.ComputeSlices or Slice.ComputeSlice. It is safe for concurrent use;
// after the final Library.Close its methods return ErrNotInitialized.
type ComputeSlice struct {
	handle
	raw   abi.ComputeSlice
	label string
}

// Info describes the compute slice (hgmlComputeInstanceGetInfo).
func (c *ComputeSlice) Info() (ComputeSliceInfo, error) {
	if err := c.check(); err != nil {
		return ComputeSliceInfo{}, err
	}
	v, ret := c.raw.GetInfo()
	return v, wrap("ComputeSlice.Info", c.label, ret)
}

// Destroy destroys the compute slice (hgmlComputeInstanceDestroy).
func (c *ComputeSlice) Destroy() error {
	if err := c.check(); err != nil {
		return err
	}
	return wrap("ComputeSlice.Destroy", c.label, c.raw.Destroy())
}
