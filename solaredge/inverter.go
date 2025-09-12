// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: Copyright (c) 2025 Matthew Penner

package solaredge

import (
	"context"
	"fmt"
	"time"

	"github.com/goburrow/modbus"
)

// Config is the configuration for a SolarEdge inverter.
type Config struct {
	Name    string `placeholder:"inverter" help:"Nickname for the SolarEdge inverter"`
	Address string `placeholder:"192.0.2.1:1502" help:"SolarEdge ModBus TCP address"`
}

// Inverter represents a connection to a SolarEdge inverter.
type Inverter struct {
	h *modbus.TCPClientHandler
	c modbus.Client
}

// New returns a new [*Inverter] configured via the provided [Config].
func New(cfg Config) (*Inverter, error) {
	h := modbus.NewTCPClientHandler(cfg.Address)
	h.Timeout = 10 * time.Second
	h.SlaveId = 0x01

	if err := h.Connect(); err != nil {
		return nil, fmt.Errorf("solaredge: failed to connect to TCP ModBus at '%s': %w", cfg.Address, err)
	}

	return &Inverter{
		h: h,
		c: modbus.NewClient(h),
	}, nil
}

// Close closes the TCP ModBus connection to the inverter.
func (i *Inverter) Close() error {
	return i.h.Close()
}

// GetDetails .
// TODO: document
func (i *Inverter) GetDetails(context.Context) (cm CommonModel, err error) {
	v, err := i.c.ReadHoldingRegisters(40000, 70)
	if err != nil {
		err = fmt.Errorf("solaredge: failed to read registers for inverter: %w", err)
		return cm, err
	}
	if cm, err = NewCommonModel(v); err != nil {
		err = fmt.Errorf("solaredge: failed to construct common model: %w", err)
	}
	return cm, err
}

// GetStatus .
// TODO: document
func (i *Inverter) GetStatus(context.Context) (cm InverterModel, err error) {
	v, err := i.c.ReadHoldingRegisters(40069, 40)
	if err != nil {
		err = fmt.Errorf("solaredge: failed to read registers for inverter: %w", err)
		return cm, err
	}
	if cm, err = NewInverterModel(v); err != nil {
		err = fmt.Errorf("solaredge: failed to construct inverter model: %w", err)
	}
	return cm, err
}

// GetMeterDetails .
// TODO: document
func (i *Inverter) GetMeterDetails(_ context.Context, id int) (cm CommonMeter, err error) {
	var addr uint16
	switch id {
	case 1:
		addr = 40121
	case 2:
		addr = 40295
	case 3:
		addr = 40469
	default:
		err = fmt.Errorf("%d", id)
		return cm, err
	}

	v, err := i.c.ReadHoldingRegisters(addr, 66)
	if err != nil {
		err = fmt.Errorf("solaredge: failed to read registers for meter %d: %w", id, err)
		return cm, err
	}
	if cm, err = NewCommonMeter(v); err != nil {
		err = fmt.Errorf("solaredge: failed to construct meter model for %d: %w", id, err)
	}
	return cm, err
}

// GetMeterStatus .
// TODO: document
func (i *Inverter) GetMeterStatus(_ context.Context, id int) (cm MeterModel, err error) {
	var addr uint16
	switch id {
	case 1:
		addr = 40188
	case 2:
		addr = 40362
	case 3:
		addr = 40537
	default:
		err = fmt.Errorf("%d", id)
		return cm, err
	}

	v, err := i.c.ReadHoldingRegisters(addr, 105)
	if err != nil {
		err = fmt.Errorf("solaredge: failed to read registers for meter %d: %w", id, err)
		return cm, err
	}
	if cm, err = NewMeterModel(v); err != nil {
		err = fmt.Errorf("solaredge: failed to construct meter model for %d: %w", id, err)
	}
	return cm, err
}
