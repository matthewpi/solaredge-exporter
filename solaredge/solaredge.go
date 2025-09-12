// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: Copyright (c) 2025 Matthew Penner

// Package solaredge .
// TODO: document
//
// ref; https://knowledge-center.solaredge.com/sites/kc/files/sunspec-implementation-technical-note.pdf
package solaredge

import (
	"bytes"
	"errors"
	"math"

	"github.com/matthewpi/solaredge-exporter/internal/uio"
)

// CommonModel .
// TODO: document
type CommonModel struct {
	C_SunSpec_ID     uint32
	C_SunSpec_DID    uint16
	C_SunSpec_Length uint16

	// C_Manufacturer .
	// TODO: document
	//
	// Example: "SolarEdge "
	C_Manufacturer []byte

	// C_Model .
	// TODO: document
	//
	// Example: "USE7600H-USMNBE78"
	C_Model []byte

	// C_Version .
	// TODO: document
	//
	// Example: "0004.0023.0036"
	C_Version []byte // Version defined in SunSpec implementation note as String(16) however is incorrect

	// C_SerialNumber .
	// TODO: document
	//
	// Example: "75140C8F"
	C_SerialNumber []byte

	// C_DeviceAddress  uint16
}

// NewCommonModel .
// TODO: document
func NewCommonModel(data []byte) (CommonModel, error) {
	buf := uio.NewBigEndianBuffer(data)
	if len(data) != 140 {
		return CommonModel{}, errors.New("Improper Data Size")
	}
	cm := CommonModel{
		C_SunSpec_ID:     buf.Read32(),
		C_SunSpec_DID:    buf.Read16(),
		C_SunSpec_Length: buf.Read16(),

		C_Manufacturer: make([]byte, 32),
		C_Model:        make([]byte, 32),
		C_Version:      make([]byte, 32),
		C_SerialNumber: make([]byte, 32),
	}
	buf.ReadBytes(cm.C_Manufacturer[:])
	buf.ReadBytes(cm.C_Model[:])
	buf.ReadBytes(cm.C_Version[:])
	buf.ReadBytes(cm.C_SerialNumber[:])
	// TODO: trim space?
	cm.C_Manufacturer = bytes.TrimSpace(bytes.Trim(cm.C_Manufacturer, "\x00"))
	cm.C_Model = bytes.Trim(cm.C_Model, "\x00")
	cm.C_Version = bytes.Trim(cm.C_Version, "\x00")
	cm.C_SerialNumber = bytes.Trim(cm.C_SerialNumber, "\x00")
	return cm, nil
}

// CommonMeter .
// TODO: document
type CommonMeter struct {
	C_SunSpec_DID    uint16
	C_SunSpec_Length uint16

	// C_Manufacturer .
	// TODO: document
	//
	// Example: "SolarEdge"
	C_Manufacturer []byte

	// C_Model .
	// TODO: document
	//
	// Example: "SE-RGMTR-1D-240C-C"
	C_Model []byte

	// C_Option .
	// TODO: document
	//
	// Example: "Production", "Export+Import"
	C_Option []byte

	// C_Version .
	// TODO: document
	//
	// Example: "3046"
	C_Version []byte // Version defined in SunSpec implementation note as String(16) however is incorrect

	// C_SerialNumber .
	// TODO: document
	//
	// Example: "617935083"
	C_SerialNumber []byte

	C_DeviceAddress uint16
}

// NewCommonMeter .
// TODO: document
func NewCommonMeter(data []byte) (CommonMeter, error) {
	buf := uio.NewBigEndianBuffer(data)
	if len(data) < 100 {
		return CommonMeter{}, errors.New("improper data size")
	}
	cm := CommonMeter{
		C_SunSpec_DID:    buf.Read16(),
		C_SunSpec_Length: buf.Read16(),

		C_Manufacturer: make([]byte, 32),
		C_Model:        make([]byte, 32),
		C_Option:       make([]byte, 16),
		C_Version:      make([]byte, 16),
		C_SerialNumber: make([]byte, 16),
	}
	buf.ReadBytes(cm.C_Manufacturer[:])
	buf.ReadBytes(cm.C_Model[:])
	buf.ReadBytes(cm.C_Option[:])
	buf.ReadBytes(cm.C_Version[:])
	buf.ReadBytes(cm.C_SerialNumber[:])
	cm.C_Manufacturer = bytes.Trim(cm.C_Manufacturer, "\x00")
	cm.C_Model = bytes.Trim(cm.C_Model, "\x00")
	cm.C_Option = bytes.Trim(cm.C_Option, "\x00")
	cm.C_Version = bytes.Trim(cm.C_Version, "\x00")
	cm.C_SerialNumber = bytes.Trim(cm.C_SerialNumber, "\x00")

	cm.C_DeviceAddress = buf.Read16()
	return cm, nil
}

// InverterStatus .
// TODO: document
type InverterStatus uint16

const (
	// InverterStatusOff means the inverter is offline.
	InverterStatusOff InverterStatus = iota + 1
	// InverterStatusSleeping means the inverter is sleeping (auto-shutdown/night mode).
	InverterStatusSleeping
	// InverterStatusStarting means the inverter is monitoring the grid and waking up.
	InverterStatusStarting
	// InverterStatusProducing means the inverter is on and producing power.
	InverterStatusProducing
	// InverterStatusThrottled means the inverter is producing power but is throttled.
	InverterStatusThrottled
	// InverterStatusShuttingDown means the inverter is shutting down.
	InverterStatusShuttingDown
	// InverterStatusFault means there is a fault with the inverter.
	InverterStatusFault
	// InverterStatusStandby means the inverter is in maintenance/setup mode.
	InverterStatusStandby
)

// InverterModel .
// TODO: document
type InverterModel struct {
	SunSpec_DID    uint16
	SunSpec_Length uint16

	// AC Total Current value (unit: amps)
	AC_Current uint16
	// AC Phase A Current value (unit: amps)
	AC_CurrentA uint16
	// AC Phase B Current value (unit: amps)
	AC_CurrentB uint16
	// AC Phase C Current value (unit: amps)
	AC_CurrentC uint16
	// AC Current scale factor
	AC_Current_SF int16

	// AC Voltage Phase AB value (unit: volts)
	AC_VoltageAB uint16
	// AC Voltage Phase BC value (unit: volts)
	AC_VoltageBC uint16
	// AC Voltage Phase CA value (unit: volts)
	AC_VoltageCA uint16
	// AC Voltage Phase A to N value (unit: volts)
	AC_VoltageAN uint16
	// AC Voltage Phase B to N value (unit: volts)
	AC_VoltageBN uint16
	// AC Voltage Phase C to N value (unit: volts)
	AC_VoltageCN uint16
	// AC Voltage scale factor
	AC_Voltage_SF int16

	// AC Power value (unit: watts)
	AC_Power int16
	// AC Power scale factor
	AC_Power_SF int16

	// AC Frequency value (unit: hertz)
	AC_Frequency uint16
	// AC Frequency scale factor
	AC_Frequency_SF int16

	// Apparent Power (unit: VA)
	AC_VA int16
	// Apparent Power scale factor
	AC_VA_SF int16

	// Reactive Power (unit: VAR)
	AC_VAR int16
	// Reactive Power scale factor
	AC_VAR_SF int16

	// Power Factor (unit: %)
	AC_PF int16
	// Power Factor scale factor
	AC_PF_SF int16

	// AC Lifetime Energy production (unit: WattHours)
	AC_Energy_WH int32
	// AC Lifetime Energy scale factor
	AC_Energy_WH_SF uint16 // spec claims this is uint16 but all the other scale factors are int16?

	// DC Current value (unit: amps)
	DC_Current uint16
	// DC Current scale factor
	DC_Current_SF int16

	// DC Voltage value (unit: volts)
	DC_Voltage uint16
	// DC Voltage scale factor
	DC_Voltage_SF int16

	// DC Power value (unit: watts)
	DC_Power int16
	// DC Power scale factor
	DC_Power_SF int16

	// Heat Sink Temperature (unit: Degrees Celsius)
	Temp_Sink int16
	// Heat Sink Temperature scale factor
	Temp_SF int16

	// Status of the inverter.
	Status InverterStatus
	// Vendor-defined operating state and error codes.
	Status_Vendor uint16
}

// NewInverterModel .
// TODO: document
func NewInverterModel(data []byte) (InverterModel, error) {
	buf := uio.NewBigEndianBuffer(data)
	if len(data) != 80 {
		return InverterModel{}, errors.New("improper data size")
	}
	im := InverterModel{
		SunSpec_DID:    buf.Read16(),
		SunSpec_Length: buf.Read16(),

		AC_Current:    buf.Read16(),
		AC_CurrentA:   buf.Read16(),
		AC_CurrentB:   buf.Read16(),
		AC_CurrentC:   buf.Read16(),
		AC_Current_SF: int16(buf.Read16()),

		AC_VoltageAB:  buf.Read16(),
		AC_VoltageBC:  buf.Read16(),
		AC_VoltageCA:  buf.Read16(),
		AC_VoltageAN:  buf.Read16(),
		AC_VoltageBN:  buf.Read16(),
		AC_VoltageCN:  buf.Read16(),
		AC_Voltage_SF: int16(buf.Read16()),

		AC_Power:    int16(buf.Read16()),
		AC_Power_SF: int16(buf.Read16()),

		AC_Frequency:    buf.Read16(),
		AC_Frequency_SF: int16(buf.Read16()),

		AC_VA:    int16(buf.Read16()),
		AC_VA_SF: int16(buf.Read16()),

		AC_VAR:    int16(buf.Read16()),
		AC_VAR_SF: int16(buf.Read16()),

		AC_PF:    int16(buf.Read16()),
		AC_PF_SF: int16(buf.Read16()),

		AC_Energy_WH:    int32(buf.Read32()),
		AC_Energy_WH_SF: buf.Read16(),

		DC_Current:    buf.Read16(),
		DC_Current_SF: int16(buf.Read16()),

		DC_Voltage:    buf.Read16(),
		DC_Voltage_SF: int16(buf.Read16()),

		DC_Power:    int16(buf.Read16()),
		DC_Power_SF: int16(buf.Read16()),
	}
	_ = buf.Read16() // Skip address as per SunSpec Technical Note
	im.Temp_Sink = int16(buf.Read16())
	_ = buf.Read16() // Skip address as per SunSpec Technical Note
	_ = buf.Read16() // Skip address as per SunSpec Technical Note
	im.Temp_SF = int16(buf.Read16())
	im.Status = InverterStatus(buf.Read16())
	im.Status_Vendor = buf.Read16()
	return im, nil
}

// MeterModel .
// TODO: document
type MeterModel struct {
	SunSpec_DID    uint16
	SunSpec_Length uint16

	// Total AC Current (sum of active phases) (unit: amps)
	M_AC_Current uint16
	// Phase A AC Current (unit: amps)
	M_AC_CurrentA uint16
	// Phase B AC Current (unit: amps)
	M_AC_CurrentB uint16
	// Phase C AC Current (unit: amps)
	M_AC_CurrentC uint16
	// AC Current scale factor
	M_AC_Current_SF int16

	M_AC_VoltageLN  uint16
	M_AC_VoltageAN  uint16
	M_AC_VoltageBN  uint16
	M_AC_VoltageCN  uint16
	M_AC_VoltageLL  uint16
	M_AC_VoltageAB  uint16
	M_AC_VoltageBC  uint16
	M_AC_VoltageCA  uint16
	M_AC_Voltage_SF int16

	M_AC_Frequency    uint16
	M_AC_Frequency_SF int16

	// Total Real Power (sum of active phases) (unit: watts)
	M_AC_Power int16
	// Phase A AC Real Power (unit: watts)
	M_AC_Power_A int16
	// Phase B AC Real Power (unit: watts)
	M_AC_Power_B int16
	// Phase C AC Real Power (unit: watts)
	M_AC_Power_C int16
	// AC Power scale factor
	M_AC_Power_SF int16

	M_AC_VA     uint16
	M_AC_VA_A   uint16
	M_AC_VA_B   uint16
	M_AC_VA_C   uint16
	M_AC_VA_SF  int16
	M_AC_VAR    uint16
	M_AC_VAR_A  uint16
	M_AC_VAR_B  uint16
	M_AC_VAR_C  uint16
	M_AC_VAR_SF int16
	M_AC_PF     uint16
	M_AC_PF_A   uint16
	M_AC_PF_B   uint16
	M_AC_PF_C   uint16
	M_AC_PF_SF  int16

	// Total Exported Real Energy (unit: WattHours)
	M_Exported uint32
	// Phase A Exported Real Energy (unit: WattHours)
	M_Exported_A uint32
	// Phase B Exported Real Energy (unit: WattHours)
	M_Exported_B uint32
	// Phase C Exported Real Energy (unit: WattHours)
	M_Exported_C uint32

	// Total Imported Real Energy (unit: WattHours)
	M_Imported uint32
	// Phase A Imported Real Energy (unit: WattHours)
	M_Imported_A uint32
	// Phase B Imported Real Energy (unit: WattHours)
	M_Imported_B uint32
	// Phase C Imported Real Energy (unit: WattHours)
	M_Imported_C uint32

	// Real Energy Scale Factor
	M_Energy_W_SF int16
}

// NewMeterModel .
// TODO: document
func NewMeterModel(data []byte) (MeterModel, error) {
	buf := uio.NewBigEndianBuffer(data)
	if len(data) <= 10 {
		return MeterModel{}, errors.New("improper data size")
	}
	mm := MeterModel{
		SunSpec_DID:       buf.Read16(),
		SunSpec_Length:    buf.Read16(),
		M_AC_Current:      buf.Read16(),
		M_AC_CurrentA:     (buf.Read16()),
		M_AC_CurrentB:     (buf.Read16()),
		M_AC_CurrentC:     (buf.Read16()),
		M_AC_Current_SF:   int16(buf.Read16()),
		M_AC_VoltageLN:    buf.Read16(),
		M_AC_VoltageAN:    buf.Read16(),
		M_AC_VoltageBN:    buf.Read16(),
		M_AC_VoltageCN:    buf.Read16(),
		M_AC_VoltageLL:    buf.Read16(),
		M_AC_VoltageAB:    buf.Read16(),
		M_AC_VoltageBC:    buf.Read16(),
		M_AC_VoltageCA:    buf.Read16(),
		M_AC_Voltage_SF:   int16(buf.Read16()),
		M_AC_Frequency:    buf.Read16(),
		M_AC_Frequency_SF: int16(buf.Read16()),
		M_AC_Power:        int16(buf.Read16()),
		M_AC_Power_A:      int16(buf.Read16()),
		M_AC_Power_B:      int16(buf.Read16()),
		M_AC_Power_C:      int16(buf.Read16()),
		M_AC_Power_SF:     int16(buf.Read16()),
		M_AC_VA:           buf.Read16(),
		M_AC_VA_A:         buf.Read16(),
		M_AC_VA_B:         buf.Read16(),
		M_AC_VA_C:         buf.Read16(),
		M_AC_VA_SF:        int16(buf.Read16()),
		M_AC_VAR:          buf.Read16(),
		M_AC_VAR_A:        buf.Read16(),
		M_AC_VAR_B:        buf.Read16(),
		M_AC_VAR_C:        buf.Read16(),
		M_AC_VAR_SF:       int16(buf.Read16()),
		M_AC_PF:           buf.Read16(),
		M_AC_PF_A:         buf.Read16(),
		M_AC_PF_B:         buf.Read16(),
		M_AC_PF_C:         buf.Read16(),
		M_AC_PF_SF:        int16(buf.Read16()),
		M_Exported:        buf.Read32(),
		M_Exported_A:      buf.Read32(),
		M_Exported_B:      buf.Read32(),
		M_Exported_C:      buf.Read32(),
		M_Imported:        buf.Read32(),
		M_Imported_A:      buf.Read32(),
		M_Imported_B:      buf.Read32(),
		M_Imported_C:      buf.Read32(),
		M_Energy_W_SF:     int16(buf.Read16()),
	}
	return mm, nil
}

// Scaled .
// TODO: document
type Scaled[T ~int16 | ~int32 | ~uint16 | ~uint32] struct {
	// V .
	// TODO: document
	V T

	// SF is the scale factor for V.
	SF int16
}

// Scale .
// TODO: document
func (s Scaled[_]) Scale() float64 {
	return float64(s.V) * math.Pow(10.0, float64(s.SF))
}

// Scaled2 .
// TODO: document
type Scaled2[T ~int16 | ~int32 | ~uint16 | ~uint32] struct {
	// V .
	// TODO: document
	V T

	// SF is the scale factor for V.
	SF uint16
}

// Scale .
// TODO: document
func (s Scaled2[_]) Scale() float64 {
	return float64(s.V) * math.Pow(10.0, float64(s.SF))
}

// ScaledMeter .
// TODO: document
type ScaledMeter struct {
	// ACAmps is the total AC current (sum of active phases).
	ACAmps Scaled[uint16]

	// ACVolts .
	// TODO: document
	ACVolts Scaled[uint16]

	// ACFrequencyHertz .
	// TODO: document
	ACFrequencyHertz Scaled[uint16]

	// ACPowerWatts is the total AC power (sum of active phases).
	ACPowerWatts Scaled[int16]

	// ExportedWatthours is the total amount of energy exported to the grid in watthours.
	ExportedWatthours Scaled[uint32]

	// ImportedWatthours is the total amount of energy imported from the grid in watthours.
	ImportedWatthours Scaled[uint32]
}

// NewScaledMeter .
// TODO: document
func NewScaledMeter(mm MeterModel) ScaledMeter {
	return ScaledMeter{
		ACAmps: Scaled[uint16]{
			V:  mm.M_AC_Current,
			SF: mm.M_AC_Current_SF,
		},

		ACVolts: Scaled[uint16]{
			V:  mm.M_AC_VoltageLN, // TODO: this is zero for me on the meter but another voltage value isn't.
			SF: mm.M_AC_Voltage_SF,
		},

		ACFrequencyHertz: Scaled[uint16]{
			V:  mm.M_AC_Frequency,
			SF: mm.M_AC_Frequency_SF,
		},

		ACPowerWatts: Scaled[int16]{
			V:  mm.M_AC_Power,
			SF: mm.M_AC_Power_SF,
		},

		ExportedWatthours: Scaled[uint32]{
			V:  mm.M_Exported,
			SF: mm.M_Energy_W_SF,
		},

		ImportedWatthours: Scaled[uint32]{
			V:  mm.M_Imported,
			SF: mm.M_Energy_W_SF,
		},
	}
}
