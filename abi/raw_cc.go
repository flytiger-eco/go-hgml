/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

/*
#include "binding.h"
*/
import "C"

import "unsafe"

// ConfComputeGpuCertificate is the GPU confidential-compute certificate chain
// (hgmlConfComputeGpuCertificate_t). The chains are returned as byte slices
// trimmed to the reported sizes.
type ConfComputeGpuCertificate struct {
	CertChainSize            uint32
	AttestationCertChainSize uint32
	CertChain                []byte
	AttestationCertChain     []byte
}

// DeviceGetConfComputeGpuCertificate wraps hgmlDeviceGetConfComputeGpuCertificate.
func DeviceGetConfComputeGpuCertificate(d DeviceHandle) (ConfComputeGpuCertificate, Status) {
	var c C.hgmlConfComputeGpuCertificate_t
	ret := status(C.w_hgmlDeviceGetConfComputeGpuCertificate(cDevice(d), &c))
	out := ConfComputeGpuCertificate{
		CertChainSize:            uint32(c.certChainSize),
		AttestationCertChainSize: uint32(c.attestationCertChainSize),
	}
	if n := int(c.certChainSize); n > 0 && n <= len(c.certChain) {
		out.CertChain = C.GoBytes(unsafe.Pointer(&c.certChain), C.int(n))
	}
	if n := int(c.attestationCertChainSize); n > 0 && n <= len(c.attestationCertChain) {
		out.AttestationCertChain = C.GoBytes(unsafe.Pointer(&c.attestationCertChain), C.int(n))
	}
	return out, ret
}

// ConfComputeGpuAttestationReport is the GPU attestation report
// (hgmlConfComputeGpuAttestationReport_t).
type ConfComputeGpuAttestationReport struct {
	IsCecAttestationReportPresent uint32
	AttestationReportSize         uint32
	CecAttestationReportSize      uint32
	Nonce                         []byte
	AttestationReport             []byte
	CecAttestationReport          []byte
}

// DeviceGetConfComputeGpuAttestationReport wraps hgmlDeviceGetConfComputeGpuAttestationReport.
func DeviceGetConfComputeGpuAttestationReport(d DeviceHandle) (ConfComputeGpuAttestationReport, Status) {
	var c C.hgmlConfComputeGpuAttestationReport_t
	ret := status(C.w_hgmlDeviceGetConfComputeGpuAttestationReport(cDevice(d), &c))
	out := ConfComputeGpuAttestationReport{
		IsCecAttestationReportPresent: uint32(c.isCecAttestationReportPresent),
		AttestationReportSize:         uint32(c.attestationReportSize),
		CecAttestationReportSize:      uint32(c.cecAttestationReportSize),
		Nonce:                         C.GoBytes(unsafe.Pointer(&c.nonce), C.int(len(c.nonce))),
	}
	if n := int(c.attestationReportSize); n > 0 && n <= len(c.attestationReport) {
		out.AttestationReport = C.GoBytes(unsafe.Pointer(&c.attestationReport), C.int(n))
	}
	if n := int(c.cecAttestationReportSize); n > 0 && n <= len(c.cecAttestationReport) {
		out.CecAttestationReport = C.GoBytes(unsafe.Pointer(&c.cecAttestationReport), C.int(n))
	}
	return out, ret
}
