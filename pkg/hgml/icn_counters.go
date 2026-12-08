/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import "github.com/flytiger-eco/go-hgml/abi"

// Scope-aware ICN counter field IDs (hgml.h). For these fields the scope ID
// selects the link index, and the device-wide total is the sum across the
// present links. They are read through the field-value API rather than the
// dedicated hgmlDeviceGetIcnLinkErrorCounter/UtilizationCounter entry points,
// which report NotSupported on some firmware even when the counters exist.
const (
	fiICNLinkPacketErrorTx   = 506 // HGML_FI_DEV_ICNLINK_PACKET_ERROR_TX
	fiICNLinkPacketErrorRx   = 507 // HGML_FI_DEV_ICNLINK_PACKET_ERROR_RX
	fiICNLinkPacketTotalTx   = 508 // HGML_FI_DEV_ICNLINK_PACKET_TOTAL_TX
	fiICNLinkPacketTotalRx   = 509 // HGML_FI_DEV_ICNLINK_PACKET_TOTAL_RX
	fiICNLinkThroughputRawTx = 140 // HGML_FI_DEV_ICNLINK_THROUGHPUT_RAW_TX
	fiICNLinkThroughputRawRx = 141 // HGML_FI_DEV_ICNLINK_THROUGHPUT_RAW_RX
)

// ICNCounters aggregates the scope-aware ICN link counters of a device into
// device-wide totals by summing across all present links. The values are the
// raw library counts (packets and bytes); no unit scaling is applied, so each
// total is the sum of the per-link raw counters. Sums are uint64 and wrap on
// overflow.
//
// Each counter is best-effort: a field whose per-sample status is degradable
// (NotSupported, FunctionNotFound or InvalidArgument) on every present link is
// listed in Unsupported and left at zero; a field supported on at least one link
// is summed over the links where it succeeds. Any other failure aborts the call.
// A device without ICN links yields an empty result (LinkCount 0) and a nil
// error, not a failure.
type ICNCounters struct {
	// LinkCount is the number of present ICN links summed over.
	LinkCount int
	// PacketTotalTx and PacketTotalRx are the summed per-link packet totals
	// (HGML_FI_DEV_ICNLINK_PACKET_TOTAL_TX/RX).
	PacketTotalTx uint64
	PacketTotalRx uint64
	// PacketErrorTx and PacketErrorRx are the summed per-link packet error
	// counts (HGML_FI_DEV_ICNLINK_PACKET_ERROR_TX/RX).
	PacketErrorTx uint64
	PacketErrorRx uint64
	// RawThroughputTx and RawThroughputRx are the summed per-link raw byte
	// throughput counters (HGML_FI_DEV_ICNLINK_THROUGHPUT_RAW_TX/RX).
	RawThroughputTx uint64
	RawThroughputRx uint64
	// Unsupported names the counter fields that were degradable on every
	// present link. It is empty when no links are present or every counter was
	// readable.
	Unsupported []string `json:",omitempty"`
}

// ICNCounters collects the device-wide ICN counter totals. It discovers the
// present links with the same presence rule as ICNLinks (a link is present when
// its state query succeeds; NotSupported and InvalidArgument mean the index is
// absent). Presence discovery probes indices 0..IcnLinkMaxLinks-1 exactly like
// ICNLinks; only the counter queries are bounded by the present links, never by
// IcnLinkMaxLinks, because firmware silently returns zero for absent link
// indices and querying them would add nothing to the totals.
func (d *Device) ICNCounters() (ICNCounters, error) {
	if err := d.check(); err != nil {
		return ICNCounters{}, err
	}
	var links []uint
	for i := uint(0); i < IcnLinkMaxLinks; i++ {
		_, ret := d.raw.GetIcnLinkState(i)
		switch ret {
		case OK:
			links = append(links, i)
		case NotSupported, InvalidArgument:
			// Link index absent on this device.
		default:
			return ICNCounters{}, wrap("ICNCounters", d.label, ret)
		}
	}

	fields := []int{
		fiICNLinkPacketTotalTx, fiICNLinkPacketTotalRx,
		fiICNLinkPacketErrorTx, fiICNLinkPacketErrorRx,
		fiICNLinkThroughputRawTx, fiICNLinkThroughputRawRx,
	}
	names := []string{
		"PacketTotalTx", "PacketTotalRx",
		"PacketErrorTx", "PacketErrorRx",
		"RawThroughputTx", "RawThroughputRx",
	}
	sums := make([]uint64, len(fields))
	seenOK := make([]bool, len(fields))
	seenDegradable := make([]bool, len(fields))

	for _, link := range links {
		fvs, ret := d.raw.GetFieldValuesForScope(fields, uint32(link))
		if ret != OK {
			if !degradableStatus(ret) {
				return ICNCounters{}, wrap("ICNCounters", d.label, ret)
			}
			for i := range fields {
				seenDegradable[i] = true
			}
			continue
		}
		if len(fvs) != len(fields) {
			return ICNCounters{}, wrap("ICNCounters", d.label, InvalidArgument)
		}
		for i, fv := range fvs {
			switch {
			case fv.Return == abi.OK:
				// These counter fields are unsigned long long values
				// (HGML_VALUE_TYPE_UNSIGNED_LONG_LONG), so UllVal is the
				// correct decoded view of the sample union; the other
				// FieldValueData fields are alternate decodings, not sums.
				sums[i] += fv.Value.UllVal
				seenOK[i] = true
			case degradableStatus(fv.Return):
				seenDegradable[i] = true
			default:
				return ICNCounters{}, wrap("ICNCounters", d.label, fv.Return)
			}
		}
	}

	c := ICNCounters{
		LinkCount:       len(links),
		PacketTotalTx:   sums[0],
		PacketTotalRx:   sums[1],
		PacketErrorTx:   sums[2],
		PacketErrorRx:   sums[3],
		RawThroughputTx: sums[4],
		RawThroughputRx: sums[5],
	}
	for i := range fields {
		if !seenOK[i] && seenDegradable[i] {
			c.Unsupported = append(c.Unsupported, names[i])
		}
	}
	return c, nil
}

// degradableStatus reports whether a raw Status signals a missing or invalid
// capability that composed APIs tolerate for optional fields. It mirrors
// degradable for callers holding a Status rather than an error.
func degradableStatus(ret Status) bool {
	return ret == NotSupported || ret == FunctionNotFound || ret == InvalidArgument
}
