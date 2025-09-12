// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: Copyright (c) 2025 Matthew Penner

package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/alecthomas/kong"
	"github.com/prometheus/client_golang/prometheus"
	versioncollector "github.com/prometheus/client_golang/prometheus/collectors/version"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/exporter-toolkit/web"

	"github.com/matthewpi/solaredge-exporter/collector"
	"github.com/matthewpi/solaredge-exporter/solaredge"
)

func main() {
	_ = kong.Parse(
		&CLI,
		kong.Name("solaredge-exporter"),
		kong.Description("Prometheus exporter for SolarEdge inverters"),
		kong.DefaultEnvars(""),
		// kong.Vars{"version": Version().Version},
	)

	logger, err := newLogger(CLI.Log)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "invalid logger configuration: %v", err)
		os.Exit(1)
		return
	}
	slog.SetDefault(logger)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err = run(ctx, logger)
	switch {
	case err == nil:
	case errors.Is(err, context.Canceled):
	default:
		logger.LogAttrs(ctx, slog.LevelError, "error while running solaredge-exporter", slog.Any("err", err))
		os.Exit(1)
	}
}

var CLI struct {
	// Version is a subcommand that will print version information for the application.
	Version kong.VersionFlag `help:"Print version information" env:"-"`

	// Log is the configuration for the application's logger.
	Log logConfig `embed:"" prefix:"log." group:"Logging"`

	// Inverter is the configuration for the SolarEdge inverter.
	Inverter solaredge.Config `embed:"" prefix:"inverter." group:"Inverter"`

	Web struct {
		SystemdSocket bool
		ConfigFile    string
		ListenAddress []string `default:":8080"`
	} `embed:"" prefix:"web." group:"Prometheus Exporter Web Configuration"`
}

// logConfig is the configuration for a logger.
type logConfig struct {
	Encoder string `enum:"json,logfmt" default:"logfmt" help:"Log encoder to use (console, json, or logfmt)"`
	Level   string `enum:"debug,info,warn,error" default:"info" help:"Minimum log level to output (debug, info, warn, or error)"`
}

// newLogger returns a new [*slog.Logger] configured via the provided [logConfig].
func newLogger(cfg logConfig) (*slog.Logger, error) {
	level, ok := map[string]slog.Level{
		"debug": slog.LevelDebug,
		"info":  slog.LevelInfo,
		"warn":  slog.LevelWarn,
		"error": slog.LevelError,
	}[cfg.Level]
	if !ok {
		return nil, fmt.Errorf("unknown log level: \"%s\"", cfg.Level)
	}
	o := &slog.HandlerOptions{
		AddSource: true,
		Level:     level,
	}
	w := os.Stderr
	var h slog.Handler
	switch cfg.Encoder {
	case "json":
		h = slog.NewJSONHandler(w, o)
	case "logfmt":
		h = slog.NewTextHandler(w, o)
	default:
		return nil, fmt.Errorf("unknown log encoder: \"%s\"", cfg.Encoder)
	}
	return slog.New(h), nil
}

func attemptConnect(ctx context.Context, logger *slog.Logger, attempts int) (iv *solaredge.Inverter, err error) {
	// Attempt to connect `x` amount of times.
	for i := 1; i <= attempts; i++ {
		// Attempt to connect to the inverter, if we are successful of ran out
		// of attempts then return immediately.
		if iv, err = solaredge.New(CLI.Inverter); err == nil || i == attempts {
			break
		}

		logger.LogAttrs(ctx, slog.LevelWarn, "failed to connect to inverter",
			slog.Int("attempt", i), slog.Any("err", err))
		logger.LogAttrs(ctx, slog.LevelInfo, "waiting 5 seconds before next attempt...")
		select {
		case <-ctx.Done():
			err = ctx.Err()
			return iv, err
		case <-time.After(5 * time.Second):
			// run next attempt
		}
	}
	return iv, err
}

func run(ctx context.Context, logger *slog.Logger) error {
	{
		i, err := attemptConnect(ctx, logger, 5)
		if err != nil {
			logger.LogAttrs(ctx, slog.LevelError, "failed to connect to inverter after 5 attempts", slog.Any("err", err))
			return err
		}
		defer i.Close()

		// Just get the inverter details to ensure we are properly connected.
		cm, err := i.GetDetails(ctx)
		if err != nil {
			return fmt.Errorf("%w", err)
		}
		logger.LogAttrs(ctx, slog.LevelInfo, "inverter", slog.Group("inverter",
			slog.String("manufacturer", string(cm.C_Manufacturer)),
			slog.String("model", string(cm.C_Model)),
			slog.String("serial", string(cm.C_SerialNumber)),
			slog.String("version", string(cm.C_Version)),
		))
	}

	// TODO: why are there two registries and why is it necessary?
	exporterMetricsRegistry := prometheus.NewRegistry()

	r := prometheus.NewRegistry()
	r.MustRegister(versioncollector.NewCollector("solaredge_exporter"))

	c, err := collector.New(ctx, slog.Default(), CLI.Inverter)
	if err != nil {
		return fmt.Errorf("failed to create collector: %w", err)
	}
	if err := r.Register(c); err != nil {
		return fmt.Errorf("failed to register collector: %w", err)
	}

	handler := promhttp.HandlerFor(
		prometheus.Gatherers{exporterMetricsRegistry, r},
		promhttp.HandlerOpts{
			ErrorHandling:       promhttp.ContinueOnError,
			MaxRequestsInFlight: 40,
		},
	)
	// Disable exporter metrics
	handler = promhttp.InstrumentMetricHandler(
		exporterMetricsRegistry, handler,
	)

	http.Handle("/metrics", handler)
	landingConfig := web.LandingConfig{
		Name:        "SolarEdge Exporter",
		Description: "Prometheus Exporter for SolarEdge inverters",
		// Version:     version.Info(),
		Links: []web.LandingLinks{
			{
				Address: "/metrics",
				Text:    "Metrics",
			},
		},
	}
	landingPage, err := web.NewLandingPage(landingConfig)
	if err != nil {
		return fmt.Errorf("failed to create landing page: %w", err)
	}
	http.Handle("/", landingPage)

	srv := &http.Server{}
	if err := web.ListenAndServe(srv, &web.FlagConfig{
		WebListenAddresses: &CLI.Web.ListenAddress,
		WebSystemdSocket:   &CLI.Web.SystemdSocket,
		WebConfigFile:      &CLI.Web.ConfigFile,
	}, logger); err != nil {
		return fmt.Errorf("failed to start http server: %w", err)
	}

	return nil
}
