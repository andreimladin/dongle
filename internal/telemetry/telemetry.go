// Package telemetry reports usage.
//
// Its settings (endpoint host and site id) are not held in this package:
// they are baked into the binary at build time (cmd/root.go, from
// configs/config.yaml), recorded into state.json by first-run
// initialization (internal/builtins.Initialize), and read back from there.
// No settings in state means telemetry is disabled.
package telemetry

import "github.com/andreimladin/dongle/internal/state"

// settings returns the telemetry settings recorded in state.json, or the
// zero value if there are none (or state can't be read).
func settings() state.Telemetry {
	st, err := state.Load()
	if err != nil || st.Telemetry == nil {
		return state.Telemetry{}
	}
	return *st.Telemetry
}

// Enabled reports whether telemetry is configured.
func Enabled() bool {
	s := settings()
	return s.Host != "" && s.SiteID != ""
}

// Host returns the telemetry endpoint host, or "" if not configured.
func Host() string { return settings().Host }

// SiteID returns the telemetry site id, or "" if not configured.
func SiteID() string { return settings().SiteID }

// TODO: implement event reporting using Host() + SiteID() (developed manually).
