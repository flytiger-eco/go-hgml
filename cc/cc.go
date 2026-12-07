/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package cc

import "github.com/flytiger-eco/go-hgml/abi"

// Capabilities returns the confidential-compute system capabilities
// (hgmlSystemGetConfComputeCapabilities). The CPUCaps and GPUsCaps fields are
// raw capability bitmasks.
func Capabilities() (abi.ConfComputeSystemCaps, error) {
	return capabilities(realBackend)
}

func capabilities(b backend) (abi.ConfComputeSystemCaps, error) {
	caps, ret := b.systemGetConfComputeCapabilities()
	return caps, wrap("Capabilities", ret)
}

// State returns the confidential-compute system state
// (hgmlSystemGetConfComputeState): environment, CC feature and dev-tools mode
// as raw codes.
func State() (abi.ConfComputeSystemState, error) {
	return state(realBackend)
}

func state(b backend) (abi.ConfComputeSystemState, error) {
	s, ret := b.systemGetConfComputeState()
	return s, wrap("State", ret)
}

// GPUsReady reports whether all confidential-compute GPUs are ready
// (hgmlSystemGetConfComputeGpusReadyState).
func GPUsReady() (bool, error) {
	return gpusReady(realBackend)
}

func gpusReady(b backend) (bool, error) {
	ready, ret := b.systemGetConfComputeGpusReadyState()
	return ready != 0, wrap("GPUsReady", ret)
}

// SetGPUsReady sets the confidential-compute GPUs-ready flag
// (hgmlSystemSetConfComputeGpusReadyState).
func SetGPUsReady(ready bool) error {
	return setGPUsReady(realBackend, ready)
}

func setGPUsReady(b backend, ready bool) error {
	var v uint
	if ready {
		v = 1
	}
	return wrap("SetGPUsReady", b.systemSetConfComputeGpusReadyState(v))
}

// MemSizeInfo returns the protected and unprotected memory sizes of the
// device in KiB (hgmlDeviceGetConfComputeMemSizeInfo).
func MemSizeInfo(d abi.DeviceHandle) (abi.ConfComputeMemSizeInfo, error) {
	return memSizeInfo(realBackend, d)
}

func memSizeInfo(b backend, d abi.DeviceHandle) (abi.ConfComputeMemSizeInfo, error) {
	info, ret := b.deviceGetConfComputeMemSizeInfo(d)
	return info, wrap("MemSizeInfo", ret)
}

// ProtectedMemoryUsage returns the protected memory total/free/usage of the
// device in bytes (hgmlDeviceGetConfComputeProtectedMemoryUsage).
func ProtectedMemoryUsage(d abi.DeviceHandle) (abi.MemoryInfo, error) {
	return protectedMemoryUsage(realBackend, d)
}

func protectedMemoryUsage(b backend, d abi.DeviceHandle) (abi.MemoryInfo, error) {
	info, ret := b.deviceGetConfComputeProtectedMemoryUsage(d)
	return info, wrap("ProtectedMemoryUsage", ret)
}

// SetUnprotectedMemSize sets the unprotected memory size of the device in
// KiB (hgmlDeviceSetConfComputeUnprotectedMemSize).
func SetUnprotectedMemSize(d abi.DeviceHandle, sizeKiB uint64) error {
	return setUnprotectedMemSize(realBackend, d, sizeKiB)
}

func setUnprotectedMemSize(b backend, d abi.DeviceHandle, sizeKiB uint64) error {
	return wrap("SetUnprotectedMemSize", b.deviceSetConfComputeUnprotectedMemSize(d, sizeKiB))
}

// GPUCertificate returns the GPU confidential-compute certificate chain
// (hgmlDeviceGetConfComputeGpuCertificate). The certificate chains are byte
// slices trimmed to the reported sizes.
func GPUCertificate(d abi.DeviceHandle) (abi.ConfComputeGpuCertificate, error) {
	return gpuCertificate(realBackend, d)
}

func gpuCertificate(b backend, d abi.DeviceHandle) (abi.ConfComputeGpuCertificate, error) {
	cert, ret := b.deviceGetConfComputeGpuCertificate(d)
	return cert, wrap("GPUCertificate", ret)
}

// GPUAttestationReport returns the GPU attestation report
// (hgmlDeviceGetConfComputeGpuAttestationReport), including the nonce and the
// optional CEC attestation report.
func GPUAttestationReport(d abi.DeviceHandle) (abi.ConfComputeGpuAttestationReport, error) {
	return gpuAttestationReport(realBackend, d)
}

func gpuAttestationReport(b backend, d abi.DeviceHandle) (abi.ConfComputeGpuAttestationReport, error) {
	report, ret := b.deviceGetConfComputeGpuAttestationReport(d)
	return report, wrap("GPUAttestationReport", ret)
}
