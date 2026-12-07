/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

package hgml

import (
	"sync"
	"testing"

	"github.com/flytiger-eco/go-hgml/abi"
)

// TestConcurrentDeviceAccess exercises concurrent reads on a shared Device and
// concurrent Open/Close on the session; run with -race to verify cleanliness.
func TestConcurrentDeviceAccess(t *testing.T) {
	fd := &fakeDevice{
		indexFn:    func() (int, abi.Status) { return 0, abi.OK },
		memoryV2Fn: func() (abi.MemoryInfoV2, abi.Status) { return abi.MemoryInfoV2{Total: 100}, abi.OK },
	}
	fi := &fakeInterface{byIndexFn: func(int) (abi.Device, abi.Status) { return fd, abi.OK }}
	lib := newLibrary(fi)
	defer lib.Close()
	dev, err := lib.Device(Index(0))
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				if _, err := dev.Index(); err != nil {
					t.Errorf("Index: %v", err)
					return
				}
				if _, err := dev.Memory(); err != nil {
					t.Errorf("Memory: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()
}

// TestConcurrentSessionOpenClose races Open/Close on a shared local session.
func TestConcurrentSessionOpenClose(t *testing.T) {
	fake := &fakeInterface{}
	sess := &session{}
	open := func() (*Library, error) {
		return sess.open(func() abi.Interface { return fake }, func(b abi.Interface) abi.Status { return b.Init() })
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				l, err := open()
				if err != nil {
					t.Errorf("open: %v", err)
					return
				}
				if err := l.Close(); err != nil {
					t.Errorf("close: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()
	if sess.refs != 0 {
		t.Fatalf("refs = %d after balanced open/close, want 0", sess.refs)
	}
}
