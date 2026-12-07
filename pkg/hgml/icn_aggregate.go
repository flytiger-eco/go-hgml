/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

// ICNLinkInfo describes one ICN interconnect link in a device snapshot. A link
// is present when its state query succeeds; Active reports whether the link is
// enabled. The detail fields are best-effort: Version is 0, P2PSupported is
// false, RemoteDeviceType is IcnDeviceUnknown and RemoteBusID is empty when
// the corresponding query fails.
type ICNLinkInfo struct {
	// Link is the link index (0..IcnLinkMaxLinks-1).
	Link uint
	// Active reports whether the link is enabled
	// (hgmlDeviceGetIcnLinkState).
	Active bool
	// Version is the link version (hgmlDeviceGetIcnLinkVersion).
	Version uint `json:",omitempty"`
	// P2PSupported reports whether the link supports peer-to-peer
	// (hgmlDeviceGetIcnLinkCapability with HGML_ICNLINK_CAP_P2P_SUPPORTED).
	P2PSupported bool
	// RemoteDeviceType is the device type at the remote end of the link
	// (hgmlDeviceGetIcnLinkRemoteDeviceType).
	RemoteDeviceType IcnLinkDeviceType
	// RemoteBusID is the PCI bus ID of the remote endpoint
	// (hgmlDeviceGetIcnLinkRemotePciInfo_v2).
	RemoteBusID string `json:",omitempty"`
}

// ICNSummary aggregates the ICN link state of a device: the per-link details
// plus present/active link counts. Devices without ICN links yield an empty
// summary, not an error.
type ICNSummary struct {
	// Links describes each present link, in link-index order.
	Links []ICNLinkInfo `json:",omitempty"`
	// TotalLinks is the number of present links.
	TotalLinks int
	// ActiveLinks is the number of present links that are enabled.
	ActiveLinks int
}

// ICNSummary collects the ICN link-state summary of the device. It probes
// links 0..IcnLinkMaxLinks-1 with the same presence rule as ICNLinks
// (NotSupported and InvalidArgument mean the index is absent and are skipped);
// any other state-query failure aborts. Per-link details are best-effort as
// documented on ICNLinkInfo. Devices without ICN support yield an empty
// summary and a nil error.
func (d *Device) ICNSummary() (ICNSummary, error) {
	links, err := d.icnLinkInfos()
	if err != nil {
		return ICNSummary{}, err
	}
	s := ICNSummary{Links: links, TotalLinks: len(links)}
	for _, l := range links {
		if l.Active {
			s.ActiveLinks++
		}
	}
	return s, nil
}

// icnLinkInfos probes every link index and collects the present links with
// best-effort details. It mirrors the ICNLinks presence rule while retaining
// the link index and state, which the []*ICNLink enumeration does not expose.
func (d *Device) icnLinkInfos() ([]ICNLinkInfo, error) {
	var out []ICNLinkInfo
	for i := uint(0); i < IcnLinkMaxLinks; i++ {
		link, err := d.ICNLink(i)
		if err != nil {
			return nil, err
		}
		active, err := link.Up()
		if err != nil {
			if absentCapability(err) {
				continue
			}
			return nil, err
		}
		info := ICNLinkInfo{Link: i, Active: active, RemoteDeviceType: IcnDeviceUnknown}
		if v, err := link.Version(); err == nil {
			info.Version = v
		}
		if v, err := link.Supports(IcnCapP2PSupported); err == nil {
			info.P2PSupported = v
		}
		if v, err := link.RemoteType(); err == nil {
			info.RemoteDeviceType = v
		}
		if v, err := link.RemotePCI(); err == nil {
			info.RemoteBusID = v.BusID
		}
		out = append(out, info)
	}
	return out, nil
}
