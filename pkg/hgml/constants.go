/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import "github.com/flytiger-eco/go-hgml/abi"

// DefaultLibraryPath is the soname resolved through the dynamic loader's search
// path (LD_LIBRARY_PATH, ldconfig cache, etc.) when WithLibrary is not used.
const DefaultLibraryPath = abi.DefaultLibraryPath

// IcnLinkMaxLinks is the maximum number of ICN links per device
// (HGML_ICNLINK_MAX_LINKS). ICNLinks enumerates indices below this bound.
const IcnLinkMaxLinks = abi.IcnLinkMaxLinks
