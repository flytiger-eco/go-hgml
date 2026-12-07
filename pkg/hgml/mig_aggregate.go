/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import "errors"

// AllSlices enumerates every MIG slice (GPU instance) on the device across the
// full discrete profile set defined by hgml.h (API 13): 0x0..0x10 and 0x50..0x54.
// There is no wildcard profile, so each concrete profile is queried in turn
// (hgmlDeviceGetGpuInstances); profiles the device reports as NotSupported or
// InvalidArgument are skipped. The same instance may be reported under more than
// one profile, so results are deduplicated by instance ID (hgmlGpuInstanceGetInfo)
// and returned in first-seen order. Any other query failure aborts the
// enumeration. A device without MIG support yields an empty result, not an error.
func (d *Device) AllSlices() ([]*Slice, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	seen := make(map[uint32]bool)
	var out []*Slice
	for _, profile := range sliceProfileSet() {
		slices, err := d.Slices(profile)
		if err != nil {
			if absentCapability(err) {
				continue
			}
			return nil, err
		}
		for _, s := range slices {
			info, err := s.Info()
			if err != nil {
				return nil, err
			}
			if seen[info.ID] {
				continue
			}
			seen[info.ID] = true
			out = append(out, s)
		}
	}
	return out, nil
}

// sliceProfileSet returns the exact discrete MIG slice profile set (header
// parity): the contiguous run 0x0..0x10 (Slice1..Slice2AllME) followed by
// 0x50..0x54 (Slice2CE..Slice14CE). It is returned fresh on each call so there is
// no shared mutable state.
func sliceProfileSet() []SliceProfile {
	set := make([]SliceProfile, 0, 22)
	for p := Slice1; p <= Slice2AllME; p++ {
		set = append(set, p)
	}
	for p := Slice2CE; p <= Slice14CE; p++ {
		set = append(set, p)
	}
	return set
}

// MIGDevices returns the MIG device handles of this physical device, ready for
// query. A device whose MIG mode is disabled or unsupported contributes nothing.
// Otherwise it enumerates indices 0..MaxSlices-1
// (hgmlDeviceGetMigDeviceHandleByIndex); an empty slot (NotFound, NotSupported or
// InvalidArgument) is skipped rather than failing the whole enumeration, while
// any other failure aborts. The returned handles share this device's session.
func (d *Device) MIGDevices() ([]*Device, error) {
	if err := d.check(); err != nil {
		return nil, err
	}
	current, _, err := d.MIGMode()
	if err != nil {
		if degradable(err) {
			return nil, nil
		}
		return nil, err
	}
	if current != MIGEnabled {
		return nil, nil
	}
	count, err := d.MaxSlices()
	if err != nil {
		if degradable(err) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]*Device, 0, count)
	for i := uint(0); i < count; i++ {
		dev, err := d.MIGDevice(i)
		if err != nil {
			if absentCapability(err) || errors.Is(err, ErrNotFound) {
				continue
			}
			return nil, err
		}
		out = append(out, dev)
	}
	return out, nil
}

// MIGDevices returns all MIG device handles across every visible physical device,
// in enumeration order. Parents that are not MIG-enabled (or whose MIG queries are
// unsupported) contribute nothing. Any hard query failure on a parent aborts the
// whole enumeration.
func (l *Library) MIGDevices() ([]*Device, error) {
	devs, err := l.Devices()
	if err != nil {
		return nil, err
	}
	var out []*Device
	for _, d := range devs {
		migs, err := d.MIGDevices()
		if err != nil {
			return nil, err
		}
		out = append(out, migs...)
	}
	return out, nil
}

// AllComputeSlices enumerates every compute slice (compute instance) within this
// MIG slice across the full discrete compute-profile set defined by hgml.h (API
// 13): 0x0..ComputeSliceProfileCount-1. Each concrete profile is queried in turn
// (hgmlGpuInstanceGetComputeInstances); profiles reported as NotSupported or
// InvalidArgument are skipped. Results are deduplicated by compute-instance ID
// (hgmlComputeInstanceGetInfo) and returned in first-seen order. Any other query
// failure aborts the enumeration.
func (s *Slice) AllComputeSlices() ([]*ComputeSlice, error) {
	if err := s.check(); err != nil {
		return nil, err
	}
	seen := make(map[uint32]bool)
	var out []*ComputeSlice
	for p := ComputeSliceProfile(0); p < ComputeSliceProfileCount; p++ {
		cs, err := s.ComputeSlices(p)
		if err != nil {
			if absentCapability(err) {
				continue
			}
			return nil, err
		}
		for _, c := range cs {
			info, err := c.Info()
			if err != nil {
				return nil, err
			}
			if seen[info.ID] {
				continue
			}
			seen[info.ID] = true
			out = append(out, c)
		}
	}
	return out, nil
}
