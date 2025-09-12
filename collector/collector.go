// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: Copyright (c) 2025 Matthew Penner

package collector

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/matthewpi/solaredge-exporter/solaredge"
	"github.com/prometheus/client_golang/prometheus"
)

// Namespace for the collector.
const Namespace = "solaredge"

// Collector .
// TODO: document
type Collector struct {
	ctx    context.Context
	logger *slog.Logger

	inverterConfig            solaredge.Config
	inverterInfo              *prometheus.Desc
	inverterStatus            *prometheus.Desc
	inverterACAmperage        *prometheus.Desc
	inverterACEnergyWatthours *prometheus.Desc
	inverterACFrequencyHertz  *prometheus.Desc
	inverterACPowerWatts      *prometheus.Desc
	inverterACVoltage         *prometheus.Desc
	inverterACVoltageAN       *prometheus.Desc
	inverterACVoltageBN       *prometheus.Desc
	inverterDCVoltage         *prometheus.Desc

	meterInfo              *prometheus.Desc
	meterACAmperage        *prometheus.Desc
	meterACVoltage         *prometheus.Desc
	meterACFrequencyHertz  *prometheus.Desc
	meterACPowerWatts      *prometheus.Desc
	meterExportedWatthours *prometheus.Desc
	meterImportedWatthours *prometheus.Desc
}

var _ prometheus.Collector = (*Collector)(nil)

// New .
// TODO: document
func New(ctx context.Context, logger *slog.Logger, ic solaredge.Config) (*Collector, error) {
	return &Collector{
		ctx:    ctx,
		logger: logger,

		inverterConfig: ic,
		inverterInfo: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "inverter", "info"),
			"", // TODO: help
			[]string{"inverter", "manufacturer", "model", "version", "serial"},
			nil,
		),
		inverterStatus: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "inverter", "status"),
			"", // TODO: help
			[]string{"inverter", "serial"},
			nil,
		),
		inverterACAmperage: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "inverter", "ac_amperage"),
			"", // TODO: help
			[]string{"inverter", "serial"},
			nil,
		),
		inverterACEnergyWatthours: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "inverter", "ac_energy_watthours"),
			"", // TODO: help
			[]string{"inverter", "serial"},
			nil,
		),
		inverterACFrequencyHertz: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "inverter", "ac_frequency_hertz"),
			"", // TODO: help
			[]string{"inverter", "serial"},
			nil,
		),
		inverterACPowerWatts: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "inverter", "ac_power_watts"),
			"", // TODO: help
			[]string{"inverter", "serial"},
			nil,
		),
		inverterACVoltage: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "inverter", "ac_voltage"),
			"", // TODO: help
			[]string{"inverter", "serial"},
			nil,
		),
		inverterACVoltageAN: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "inverter", "ac_voltage_an"),
			"", // TODO: help
			[]string{"inverter", "serial"},
			nil,
		),
		inverterACVoltageBN: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "inverter", "ac_voltage_bn"),
			"", // TODO: help
			[]string{"inverter", "serial"},
			nil,
		),
		inverterDCVoltage: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "inverter", "dc_voltage"),
			"", // TODO: help
			[]string{"inverter", "serial"},
			nil,
		),

		meterInfo: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "meter", "info"),
			"", // TODO: help
			[]string{"inverter", "inverter_serial", "manufacturer", "model", "version", "serial", "option"},
			nil,
		),
		meterACAmperage: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "meter", "ac_amperage"),
			"", // TODO: help
			[]string{"inverter", "inverter_serial", "meter_serial", "meter_option"},
			nil,
		),
		meterACVoltage: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "meter", "ac_voltage"),
			"", // TODO: help
			[]string{"inverter", "inverter_serial", "meter_serial", "meter_option"},
			nil,
		),
		meterACFrequencyHertz: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "meter", "ac_frequency_hertz"),
			"", // TODO: help
			[]string{"inverter", "inverter_serial", "meter_serial", "meter_option"},
			nil,
		),
		meterACPowerWatts: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "meter", "ac_power_watts"),
			"", // TODO: help
			[]string{"inverter", "inverter_serial", "meter_serial", "meter_option"},
			nil,
		),
		meterExportedWatthours: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "meter", "exported_watthours"),
			"", // TODO: help
			[]string{"inverter", "inverter_serial", "meter_serial", "meter_option"},
			nil,
		),
		meterImportedWatthours: prometheus.NewDesc(
			prometheus.BuildFQName(Namespace, "meter", "imported_watthours"),
			"", // TODO: help
			[]string{"inverter", "inverter_serial", "meter_serial", "meter_option"},
			nil,
		),
	}, nil
}

// Describe gathers descriptions of Metrics.
func (c *Collector) Describe(desc chan<- *prometheus.Desc) {
	desc <- c.inverterInfo
	desc <- c.inverterStatus
	desc <- c.inverterACAmperage
	desc <- c.inverterACEnergyWatthours
	desc <- c.inverterACFrequencyHertz
	desc <- c.inverterACPowerWatts
	desc <- c.inverterACVoltage
	desc <- c.inverterACVoltageAN
	desc <- c.inverterACVoltageBN
	desc <- c.inverterDCVoltage

	desc <- c.meterInfo
	desc <- c.meterACAmperage
	desc <- c.meterACVoltage
	desc <- c.meterACFrequencyHertz
	desc <- c.meterACPowerWatts
	desc <- c.meterExportedWatthours
	desc <- c.meterImportedWatthours
}

// Collect gathers metrics from the SolarEdge Inverter.
func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	if err := c.collect(c.ctx, ch); err != nil {
		c.logger.LogAttrs(c.ctx, slog.LevelError, "failed to collect metrics", slog.Any("err", err))
	}
}

// collect gathers metrics from the SolarEdge Inverter.
func (c *Collector) collect(ctx context.Context, ch chan<- prometheus.Metric) error {
	// After a while, the underlying TCP connection closes. To prevent that
	// from causing issues, we open a connection per-collection cycle and
	// close it once we are finished.
	i, err := solaredge.New(c.inverterConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to inverter: %w", err)
	}
	defer i.Close()

	d, err := i.GetDetails(ctx)
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	ch <- prometheus.MustNewConstMetric(
		c.inverterInfo,
		prometheus.GaugeValue,
		0,
		c.inverterConfig.Name,
		string(d.C_Manufacturer),
		string(d.C_Model),
		string(d.C_Version),
		string(d.C_SerialNumber),
	)

	is, err := i.GetStatus(ctx)
	if err != nil {
		return fmt.Errorf("%w", err)
	}

	ch <- prometheus.MustNewConstMetric(
		c.inverterStatus,
		prometheus.GaugeValue,
		float64(is.Status),
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
	)
	ch <- prometheus.MustNewConstMetric(
		c.inverterACAmperage,
		prometheus.GaugeValue,
		solaredge.Scaled[uint16]{
			V:  is.AC_Current,
			SF: is.AC_Current_SF,
		}.Scale(),
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
	)
	ch <- prometheus.MustNewConstMetric(
		c.inverterACEnergyWatthours,
		prometheus.GaugeValue,
		solaredge.Scaled2[int32]{
			V:  is.AC_Energy_WH,
			SF: is.AC_Energy_WH_SF,
		}.Scale(),
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
	)
	ch <- prometheus.MustNewConstMetric(
		c.inverterACFrequencyHertz,
		prometheus.GaugeValue,
		solaredge.Scaled[uint16]{
			V:  is.AC_Frequency,
			SF: is.AC_Frequency_SF,
		}.Scale(),
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
	)
	ch <- prometheus.MustNewConstMetric(
		c.inverterACPowerWatts,
		prometheus.GaugeValue,
		solaredge.Scaled[int16]{
			V:  is.AC_Power,
			SF: is.AC_Power_SF,
		}.Scale(),
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
	)
	ch <- prometheus.MustNewConstMetric(
		c.inverterACVoltage,
		prometheus.GaugeValue,
		solaredge.Scaled[uint16]{
			V:  is.AC_VoltageAB,
			SF: is.AC_Voltage_SF,
		}.Scale(),
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
	)
	ch <- prometheus.MustNewConstMetric(
		c.inverterACVoltageAN,
		prometheus.GaugeValue,
		solaredge.Scaled[uint16]{
			V:  is.AC_VoltageAN,
			SF: is.AC_Voltage_SF,
		}.Scale(),
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
	)
	ch <- prometheus.MustNewConstMetric(
		c.inverterACVoltageBN,
		prometheus.GaugeValue,
		solaredge.Scaled[uint16]{
			V:  is.AC_VoltageBN,
			SF: is.AC_Voltage_SF,
		}.Scale(),
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
	)

	ch <- prometheus.MustNewConstMetric(
		c.inverterDCVoltage,
		prometheus.GaugeValue,
		solaredge.Scaled[uint16]{
			V:  is.DC_Voltage,
			SF: is.DC_Voltage_SF,
		}.Scale(),
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
	)

	// TODO: add a config option for what meters to fetch.
	for j := range 2 {
		if err := c.collectMeter(ctx, i, j+1, d, ch); err != nil {
			return fmt.Errorf("%w", err)
		}
	}

	return nil
}

// collectMeter gathers metrics from a SolarEdge Meter.
func (c *Collector) collectMeter(ctx context.Context, i *solaredge.Inverter, id int, d solaredge.CommonModel, ch chan<- prometheus.Metric) error {
	md, err := i.GetMeterDetails(ctx, id)
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	ch <- prometheus.MustNewConstMetric(
		c.meterInfo,
		prometheus.GaugeValue,
		0,
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
		string(md.C_Manufacturer),
		string(md.C_Model),
		string(md.C_Version),
		string(md.C_SerialNumber),
		string(md.C_Option),
	)

	ms, err := i.GetMeterStatus(ctx, id)
	if err != nil {
		return fmt.Errorf("%w", err)
	}
	sm := solaredge.NewScaledMeter(ms)

	ch <- prometheus.MustNewConstMetric(
		c.meterACAmperage,
		prometheus.GaugeValue,
		sm.ACAmps.Scale(),
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
		string(md.C_SerialNumber),
		string(md.C_Option),
	)
	ch <- prometheus.MustNewConstMetric(
		c.meterACVoltage,
		prometheus.GaugeValue,
		sm.ACVolts.Scale(),
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
		string(md.C_SerialNumber),
		string(md.C_Option),
	)
	ch <- prometheus.MustNewConstMetric(
		c.meterACFrequencyHertz,
		prometheus.GaugeValue,
		sm.ACFrequencyHertz.Scale(),
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
		string(md.C_SerialNumber),
		string(md.C_Option),
	)
	ch <- prometheus.MustNewConstMetric(
		c.meterACPowerWatts,
		prometheus.GaugeValue,
		sm.ACPowerWatts.Scale(),
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
		string(md.C_SerialNumber),
		string(md.C_Option),
	)
	ch <- prometheus.MustNewConstMetric(
		c.meterExportedWatthours,
		prometheus.GaugeValue,
		sm.ExportedWatthours.Scale(),
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
		string(md.C_SerialNumber),
		string(md.C_Option),
	)
	ch <- prometheus.MustNewConstMetric(
		c.meterImportedWatthours,
		prometheus.GaugeValue,
		sm.ImportedWatthours.Scale(),
		c.inverterConfig.Name,
		string(d.C_SerialNumber),
		string(md.C_SerialNumber),
		string(md.C_Option),
	)

	return nil
}
