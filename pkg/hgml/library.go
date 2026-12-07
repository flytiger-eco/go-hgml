/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"sync"

	"github.com/flytiger-eco/go-hgml/abi"
	"github.com/flytiger-eco/go-hgml/host"
)

// Option configures a Library at Open time. Options apply to the first Open in
// the process: HGML is loaded and initialized once per process, so later Opens
// join the existing session and their options are ignored.
type Option func(*config)

// config holds the resolved Open options.
type config struct {
	path     string
	flags    InitFlags
	hasFlags bool
}

// WithLibrary overrides the path passed to dlopen. It accepts a soname
// (resolved via the loader search path, e.g. LD_LIBRARY_PATH) or an absolute
// file path. An empty path is ignored. Because the library is loaded once per
// process, the path used by the first successful Open wins.
func WithLibrary(path string) Option {
	return func(c *config) {
		if path != "" {
			c.path = path
		}
	}
}

// WithInitFlags initializes HGML with the given flags (hgmlInitWithFlags)
// instead of the default hgmlInit_v2. It applies only to the first Open in the
// process.
func WithInitFlags(flags InitFlags) Option {
	return func(c *config) {
		c.flags = flags
		c.hasFlags = true
	}
}

// Library is an open reference to the HGML management library. Obtain one with
// Open and release it with Close. HGML is loaded and initialized once per
// process: the first Open performs the load/init and each Open adds a reference;
// the final Close shuts HGML down and unloads the library. A Library is safe for
// concurrent use, but Close must not be called concurrently with active calls on
// the same instance.
type Library struct {
	mu     sync.Mutex
	closed bool
	sess   *session
	gen    uint64
	hostFS host.FS
}

// session is the reference-counted HGML lifecycle shared by Library instances.
// All fields are guarded by mu. gen is a generation token bumped each time the
// session is (re)initialized from zero references; handles captured under an old
// generation become invalid after the final Close.
type session struct {
	mu      sync.Mutex
	refs    int
	gen     uint64
	backend abi.Interface
	unload  func() // invoked after the final Shutdown; nil for injected sessions
}

// procSession is the single process-wide HGML session. It mirrors the C
// library's process-global state (one dlopen handle, one Init/Shutdown), so it
// is necessarily a package-level value; every access is serialized by its mutex.
var procSession = &session{unload: abi.Unload}

// Open loads libhgml.so and initializes HGML, returning a Library reference.
// The first Open in the process performs the load and init (hgmlInit_v2, or
// hgmlInitWithFlags when WithInitFlags is set); subsequent Opens increment a
// process-wide reference count and reuse the session. Each successful Open must
// be paired with a Close; the final Close shuts HGML down and unloads the
// library. On failure Open returns a nil Library and an error classifiable with
// errors.Is (e.g. ErrLibraryNotFound).
func Open(opts ...Option) (*Library, error) {
	cfg := config{path: DefaultLibraryPath}
	for _, opt := range opts {
		opt(&cfg)
	}
	newBackend := func() abi.Interface { return abi.New(abi.WithLibraryPath(cfg.path)) }
	init := func(b abi.Interface) Status { return b.Init() }
	if cfg.hasFlags {
		init = func(b abi.Interface) Status { return b.InitWithFlags(uint32(cfg.flags)) }
	}
	return procSession.open(newBackend, init)
}

// newLibrary wraps an injected backend in an isolated Library for testing. It
// does not load or initialize anything; the backend is treated as already
// initialized. Close shuts the backend down once. This is the mock seam: tests
// pass a fake abi.Interface and exercise the product surface without hardware.
func newLibrary(b abi.Interface) *Library {
	s := &session{refs: 1, gen: 1, backend: b}
	return &Library{sess: s, gen: 1, hostFS: host.New()}
}

// open joins or initializes the session under lock. newBackend is invoked only
// when the session has no references; init performs the raw initialization.
func (s *session) open(newBackend func() abi.Interface, init func(abi.Interface) Status) (*Library, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.refs == 0 {
		b := newBackend()
		if ret := init(b); ret != OK {
			if s.unload != nil {
				s.unload()
			}
			return nil, wrap("Open", "", ret)
		}
		s.backend = b
		s.gen++
	}
	s.refs++
	return &Library{sess: s, gen: s.gen, hostFS: host.New()}, nil
}

// Close releases this Library reference. It is idempotent: closing an
// already-closed instance is a no-op and does not decrement the reference count
// again. The final Close (reference count reaches zero) shuts HGML down and
// unloads the library; afterwards all handles from this session return
// ErrNotInitialized. Close returns the Shutdown status of the final Close, or
// nil otherwise.
func (l *Library) Close() error {
	l.mu.Lock()
	if l.closed {
		l.mu.Unlock()
		return nil
	}
	l.closed = true
	l.mu.Unlock()
	return l.sess.release()
}

// release decrements the reference count and, on the final release, shuts the
// backend down and unloads the library.
func (s *session) release() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.refs == 0 {
		return nil
	}
	s.refs--
	if s.refs > 0 {
		return nil
	}
	ret := s.backend.Shutdown()
	s.backend = nil
	if s.unload != nil {
		s.unload()
	}
	return wrap("Close", "", ret)
}

// acquire returns the active backend if the session is live and gen matches the
// current generation; otherwise it returns ErrNotInitialized.
func (s *session) acquire(gen uint64) (abi.Interface, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.refs == 0 || s.gen != gen {
		return nil, ErrNotInitialized
	}
	return s.backend, nil
}

// live returns the active backend for this Library, guarding against a closed
// instance and a stale generation.
func (l *Library) live() (abi.Interface, error) {
	l.mu.Lock()
	closed := l.closed
	l.mu.Unlock()
	if closed {
		return nil, ErrNotInitialized
	}
	return l.sess.acquire(l.gen)
}

// device wraps a raw device handle into a product Device bound to this Library's
// session and host filesystem.
func (l *Library) device(raw abi.Device, label string) *Device {
	return &Device{handle: handle{sess: l.sess, gen: l.gen}, raw: raw, label: label, hostFS: l.hostFS}
}

// DeviceCount returns the number of PPU devices visible to HGML
// (hgmlDeviceGetCount_v2).
func (l *Library) DeviceCount() (int, error) {
	b, err := l.live()
	if err != nil {
		return 0, err
	}
	n, ret := b.DeviceGetCount()
	return n, wrap("DeviceCount", "", ret)
}

// Devices returns all visible devices in enumeration order
// (hgmlDeviceGetCount_v2 + hgmlDeviceGetHandleByIndex_v2). It fails if any index
// cannot be resolved.
func (l *Library) Devices() ([]*Device, error) {
	b, err := l.live()
	if err != nil {
		return nil, err
	}
	n, ret := b.DeviceGetCount()
	if ret != OK {
		return nil, wrap("DeviceCount", "", ret)
	}
	devs := make([]*Device, 0, n)
	for i := 0; i < n; i++ {
		raw, ret := b.DeviceGetHandleByIndex(i)
		if ret != OK {
			return nil, wrap("Device", Index(i).String(), ret)
		}
		devs = append(devs, l.device(raw, Index(i).String()))
	}
	return devs, nil
}

// Device resolves a DeviceID (index, UUID, serial or PCI bus ID) to a Device.
// It returns a nil Device and an error on any non-OK status.
func (l *Library) Device(id DeviceID) (*Device, error) {
	b, err := l.live()
	if err != nil {
		return nil, err
	}
	raw, ret := id.resolve(b)
	if ret != OK {
		return nil, wrap("Device", id.String(), ret)
	}
	return l.device(raw, id.String()), nil
}

// DriverVersion returns the loaded PPU driver version string
// (hgmlSystemGetDriverVersion).
func (l *Library) DriverVersion() (string, error) {
	b, err := l.live()
	if err != nil {
		return "", err
	}
	v, ret := b.SystemGetDriverVersion()
	return v, wrap("DriverVersion", "", ret)
}

// Version returns the HGML library version string (hgmlSystemGetHGMLVersion).
func (l *Library) Version() (string, error) {
	b, err := l.live()
	if err != nil {
		return "", err
	}
	v, ret := b.SystemGetHGMLVersion()
	return v, wrap("Version", "", ret)
}

// HGGCDriverVersion returns the HGGC driver version as a packed integer
// (hgmlSystemGetHggcDriverVersion_v2).
func (l *Library) HGGCDriverVersion() (int, error) {
	b, err := l.live()
	if err != nil {
		return 0, err
	}
	v, ret := b.SystemGetHggcDriverVersionV2()
	return v, wrap("HGGCDriverVersion", "", ret)
}

// HICFirmware returns the firmware versions of the hardware bridge controllers
// (HIC) in the system (hgmlSystemGetHicVersion).
func (l *Library) HICFirmware() ([]HwbcEntry, error) {
	b, err := l.live()
	if err != nil {
		return nil, err
	}
	entries, ret := b.SystemGetHicVersion()
	return entries, wrap("HICFirmware", "", ret)
}

// ICNBandwidthMode returns the system ICN link bandwidth mode
// (hgmlSystemGetIcnLinkBwMode).
func (l *Library) ICNBandwidthMode() (uint, error) {
	b, err := l.live()
	if err != nil {
		return 0, err
	}
	mode, ret := b.SystemGetIcnLinkBwMode()
	return mode, wrap("ICNBandwidthMode", "", ret)
}

// SetICNBandwidthMode sets the system ICN link bandwidth mode
// (hgmlSystemSetIcnLinkBwMode).
func (l *Library) SetICNBandwidthMode(mode uint) error {
	b, err := l.live()
	if err != nil {
		return err
	}
	return wrap("SetICNBandwidthMode", "", b.SystemSetIcnLinkBwMode(mode))
}

// DevicesOnCPU returns the devices associated with a CPU number
// (hgmlSystemGetTopologyGpuSet).
func (l *Library) DevicesOnCPU(cpu uint) ([]*Device, error) {
	b, err := l.live()
	if err != nil {
		return nil, err
	}
	raws, ret := b.SystemGetTopologyGpuSet(cpu)
	if ret != OK {
		return nil, wrap("DevicesOnCPU", "", ret)
	}
	devs := make([]*Device, 0, len(raws))
	for i, raw := range raws {
		devs = append(devs, l.device(raw, Index(i).String()))
	}
	return devs, nil
}

// ChassisCount returns the number of chassis units in the system
// (hgmlUnitGetCount).
func (l *Library) ChassisCount() (uint, error) {
	b, err := l.live()
	if err != nil {
		return 0, err
	}
	n, ret := b.ChassisGetCount()
	return n, wrap("ChassisCount", "", ret)
}

// Chassis returns the chassis unit at the given index
// (hgmlUnitGetHandleByIndex). It returns a nil Chassis on any non-OK status.
func (l *Library) Chassis(index uint) (*Chassis, error) {
	b, err := l.live()
	if err != nil {
		return nil, err
	}
	raw, ret := b.ChassisGetHandleByIndex(index)
	if ret != OK {
		return nil, wrap("Chassis", "", ret)
	}
	return &Chassis{handle: handle{sess: l.sess, gen: l.gen}, raw: raw, hostFS: l.hostFS}, nil
}
