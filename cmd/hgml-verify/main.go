/*
 * Copyright 2026 Zhejiang Runhe Cloud Intelligence Technology Co., Ltd.
 * SPDX-License-Identifier: Apache-2.0
 */

// Command hgml-verify prints a read-only JSON report of the PPU devices visible
// through the go-hgml product API (github.com/flytiger-eco/go-hgml/pkg/hgml).
// It is a community example of the SDK's identity, resource, thermal, power,
// PCI, ECC, process, fabric, ICN, MIG and topology queries.
//
// The program requires libhgml.so and its dependencies (for example libuki.so)
// to be resolvable by the dynamic loader, typically via LD_LIBRARY_PATH. It
// never issues a mutating HGML call. The --mutating flag is reserved for future
// scratch-hardware examples and is refused here so this binary cannot change
// device state. NotSupported and FunctionNotFound results are reported as
// degraded capabilities rather than treated as fatal errors.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/flytiger-eco/go-hgml/pkg/hgml"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "hgml-verify:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) (err error) {
	fs := flag.NewFlagSet("hgml-verify", flag.ContinueOnError)
	mutating := fs.Bool("mutating", false, "refused: this example contains no mutating operations")
	if parseErr := fs.Parse(args); parseErr != nil {
		return parseErr
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected arguments: %v", fs.Args())
	}
	if gateErr := ensureReadOnly(*mutating); gateErr != nil {
		return gateErr
	}

	lib, openErr := hgml.Open()
	if openErr != nil {
		return fmt.Errorf("open HGML: %w", openErr)
	}
	defer func() {
		if closeErr := lib.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close HGML: %w", closeErr)
		}
	}()

	rep := collect(lib)
	enc := json.NewEncoder(out)
	enc.SetIndent("", "  ")
	return enc.Encode(rep)
}

// ensureReadOnly refuses the reserved mutating mode. This example deliberately
// implements no destructive call path.
func ensureReadOnly(mutating bool) error {
	if mutating {
		return errors.New("--mutating is refused: hgml-verify is a read-only example")
	}
	return nil
}

// result holds either a successful value or a classified query failure.
type result[T any] struct {
	Value *T       `json:"value,omitempty"`
	Error *failure `json:"error,omitempty"`
}

// failure describes a query error. Degraded marks NotSupported and
// FunctionNotFound, which the report tolerates without failing the program.
type failure struct {
	Message  string `json:"message"`
	Status   string `json:"status,omitempty"`
	Code     int    `json:"code,omitempty"`
	Degraded bool   `json:"degraded,omitempty"`
}

func capture[T any](fn func() (T, error)) result[T] {
	v, err := fn()
	if err != nil {
		return result[T]{Error: describeError(err)}
	}
	return result[T]{Value: &v}
}

func describeError(err error) *failure {
	f := &failure{Message: err.Error()}
	if code, ok := hgml.StatusOf(err); ok {
		f.Status = code.String()
		f.Code = int(code)
		f.Degraded = code == hgml.NotSupported || code == hgml.FunctionNotFound
	}
	return f
}

type report struct {
	GeneratedAt  time.Time               `json:"generatedAt"`
	ReadOnly     bool                    `json:"readOnly"`
	System       result[hgml.SystemInfo] `json:"system"`
	DeviceCount  result[int]             `json:"deviceCount"`
	Devices      []deviceReport          `json:"devices,omitempty"`
	DevicesError *failure                `json:"devicesError,omitempty"`
	Topology     topologyReport          `json:"topology"`
	MIGDevices   migDevicesReport        `json:"migDevices"`
}

type topologyReport struct {
	Matrix        result[[][]hgml.TopologyLevel] `json:"matrix"`
	NearestGroups result[nearestGroups]          `json:"nearestGroups"`
}

type nearestGroups struct {
	Level  hgml.TopologyLevel `json:"level"`
	Groups [][]int            `json:"groups"`
}

type deviceReport struct {
	Index            result[int]                `json:"index"`
	UUID             result[string]             `json:"uuid"`
	Name             result[string]             `json:"name"`
	Serial           result[string]             `json:"serial"`
	Brand            result[hgml.Brand]         `json:"brand"`
	Architecture     result[hgml.Architecture]  `json:"architecture"`
	CoreCount        result[uint]               `json:"coreCount"`
	Memory           result[hgml.MemoryUsage]   `json:"memory"`
	Usage            result[hgml.Usage]         `json:"usage"`
	Temperature      result[uint]               `json:"temperature"`
	PowerUsage       result[uint]               `json:"powerUsage"`
	Clocks           clockReport                `json:"clocks"`
	PCI              result[hgml.PCIInfo]       `json:"pci"`
	ECCMode          result[eccMode]            `json:"eccMode"`
	ComputeProcesses result[[]hgml.ProcessInfo] `json:"computeProcesses"`
	Fabric           result[hgml.FabricInfo]    `json:"fabric"`
	ICNLinks         icnLinksReport             `json:"icnLinks"`
	MIGMode          result[migMode]            `json:"migMode"`
	Describe         result[hgml.DeviceInfo]    `json:"describe"`
	Metrics          result[hgml.Metrics]       `json:"metrics"`
	CPUs             result[[]int]              `json:"cpus"`
}

type clockReport struct {
	Graphics result[uint] `json:"graphics"`
	SM       result[uint] `json:"sm"`
	Memory   result[uint] `json:"memory"`
	Video    result[uint] `json:"video"`
}

type eccMode struct {
	Current hgml.EnableState `json:"current"`
	Pending hgml.EnableState `json:"pending"`
}

type migMode struct {
	Current hgml.MIGMode `json:"current"`
	Pending hgml.MIGMode `json:"pending"`
}

type icnLinksReport struct {
	Count  int            `json:"count"`
	States []result[bool] `json:"states,omitempty"`
	Error  *failure       `json:"error,omitempty"`
}

type migDevicesReport struct {
	Count   int               `json:"count"`
	Devices []migDeviceReport `json:"devices,omitempty"`
	Error   *failure          `json:"error,omitempty"`
}

type migDeviceReport struct {
	Index  result[int]              `json:"index"`
	UUID   result[string]           `json:"uuid"`
	Name   result[string]           `json:"name"`
	Memory result[hgml.MemoryUsage] `json:"memory"`
}

func collect(lib *hgml.Library) report {
	rep := report{
		GeneratedAt: time.Now().UTC(),
		ReadOnly:    true,
		System:      capture(lib.Describe),
		DeviceCount: capture(lib.DeviceCount),
		MIGDevices:  collectMIGDevices(lib),
	}

	devs, err := lib.Devices()
	if err != nil {
		rep.DevicesError = describeError(err)
		return rep
	}
	for _, dev := range devs {
		rep.Devices = append(rep.Devices, collectDevice(dev))
	}
	rep.Topology = collectTopology(devs)
	return rep
}

func collectDevice(dev *hgml.Device) deviceReport {
	return deviceReport{
		Index:        capture(dev.Index),
		UUID:         capture(dev.UUID),
		Name:         capture(dev.Name),
		Serial:       capture(dev.Serial),
		Brand:        capture(dev.Brand),
		Architecture: capture(dev.Architecture),
		CoreCount:    capture(dev.CoreCount),
		Memory:       capture(dev.Memory),
		Usage:        capture(dev.Usage),
		Temperature:  capture(func() (uint, error) { return dev.Temperature(hgml.TempSensorGPU) }),
		PowerUsage:   capture(dev.PowerUsage),
		Clocks: clockReport{
			Graphics: capture(func() (uint, error) { return dev.Clock(hgml.ClockGraphics) }),
			SM:       capture(func() (uint, error) { return dev.Clock(hgml.ClockSM) }),
			Memory:   capture(func() (uint, error) { return dev.Clock(hgml.ClockMem) }),
			Video:    capture(func() (uint, error) { return dev.Clock(hgml.ClockVideo) }),
		},
		PCI: capture(dev.PCI),
		ECCMode: capture(func() (eccMode, error) {
			current, pending, err := dev.ECCMode()
			return eccMode{Current: current, Pending: pending}, err
		}),
		ComputeProcesses: capture(dev.ComputeProcesses),
		Fabric:           capture(dev.Fabric), //nolint:staticcheck // current library exports only the deprecated v1 fabric query
		ICNLinks:         collectICNLinks(dev),
		MIGMode: capture(func() (migMode, error) {
			current, pending, err := dev.MIGMode()
			return migMode{Current: current, Pending: pending}, err
		}),
		Describe: capture(dev.Describe),
		Metrics:  capture(dev.Metrics),
		CPUs:     capture(dev.CPUs),
	}
}

func collectICNLinks(dev *hgml.Device) icnLinksReport {
	links, err := dev.ICNLinks()
	if err != nil {
		return icnLinksReport{Error: describeError(err)}
	}
	r := icnLinksReport{Count: len(links)}
	for _, link := range links {
		r.States = append(r.States, capture(link.Up))
	}
	return r
}

func collectTopology(devs []*hgml.Device) topologyReport {
	return topologyReport{
		Matrix: capture(func() ([][]hgml.TopologyLevel, error) { return hgml.TopologyMatrix(devs) }),
		NearestGroups: capture(func() (nearestGroups, error) {
			groups, err := hgml.NearestGroups(devs, hgml.TopologyNode)
			return nearestGroups{Level: hgml.TopologyNode, Groups: groups}, err
		}),
	}
}

func collectMIGDevices(lib *hgml.Library) migDevicesReport {
	devs, err := lib.MIGDevices()
	if err != nil {
		return migDevicesReport{Error: describeError(err)}
	}
	r := migDevicesReport{Count: len(devs)}
	for _, dev := range devs {
		r.Devices = append(r.Devices, migDeviceReport{
			Index:  capture(dev.Index),
			UUID:   capture(dev.UUID),
			Name:   capture(dev.Name),
			Memory: capture(dev.Memory),
		})
	}
	return r
}
