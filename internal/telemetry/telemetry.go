// Package telemetry reports usage.
//
// The telemetry host and site id are build-time build inputs — baked in via
// -ldflags at build time (see cmd/root.go and configs/config.yaml) and wired
// into this package once at startup via SetDefaults, the same way the index
// feed identity is wired into internal/index. A plain `go build` leaves them
// unset (empty host, site id 0), i.e. telemetry disabled.
package telemetry

var (
	host   = "" // telemetry endpoint host (wired in via SetDefaults)
	siteId = 0  // telemetry site id (wired in via SetDefaults)
)

// SetDefaults wires the build-time-injected telemetry settings into this
// package. Called once at startup (see cmd/root.go's Execute).
func SetDefaults(h string, site int) {
	host = h
	siteId = site
}

// Enabled reports whether telemetry is configured.
func Enabled() bool { return host != "" && siteId > 0 }

// Host returns the telemetry endpoint host.
func Host() string { return host }

// SiteID returns the telemetry site id.
func SiteID() int { return siteId }

// TODO: implement event reporting using host + siteId (developed manually).
