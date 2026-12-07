/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package abi

// InitFlags are the bit flags accepted by InitWithFlags (hgmlInitWithFlags).
type InitFlags uint32

// Init flags (hgml.h).
const (
	// InitNoGPUs skips GPU discovery during initialization (HGML_INIT_FLAG_NO_GPUS).
	InitNoGPUs InitFlags = 1
	// InitNoAttach skips attaching to the driver (HGML_INIT_FLAG_NO_ATTACH).
	InitNoAttach InitFlags = 2
)

// MIGMode is the MIG enablement state of a device (hgmlDeviceGet/SetMigMode).
type MIGMode uint

// MIG modes.
const (
	MIGDisabled MIGMode = 0
	MIGEnabled  MIGMode = 1
)
