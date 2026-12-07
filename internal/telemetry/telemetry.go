// Package telemetry reports usage. host and siteId are injected at build time
// from configs/config.yaml via -ldflags -X.
package telemetry

var (
	host   = "" // telemetry endpoint host (injected)
	siteId = "" // telemetry site id (injected)
)

// Enabled reports whether telemetry is configured.
func Enabled() bool { return host != "" && siteId != "" }

// Host returns the injected telemetry endpoint host.
func Host() string { return host }

// SiteID returns the injected telemetry site id.
func SiteID() string { return siteId }

// TODO: implement event reporting using host + siteId (developed manually).
