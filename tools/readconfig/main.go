// Command readconfig is a build-time-only helper — NOT a dongle subcommand
// and not part of the host↔plugin contract. scripts/build.sh shells out to
// it to read configs/config.yaml (the general build config: the index feed
// identity and the telemetry settings) and print it back out as eval-able
// shell assignments — so
// the script itself hardcodes none of it. It reuses gopkg.in/yaml.v3 (already a
// dependency, via internal/index) rather than pulling in a YAML CLI tool.
//
// Usage:
//
//	go run ./tools/readconfig [--index] [--telemetry] [--file <path>]
//
// --index prints INDEX_ORG/INDEX_PROJECT/INDEX_FEED/INDEX_PACKAGE as
// eval-able shell assignments.
//
// --telemetry prints TELEMETRY_HOST/TELEMETRY_SITEID as eval-able shell
// assignments. telemetry.siteId must be an integer; anything else is
// rejected as an invalid config.
//
// At least one of --index/--telemetry is required; both may be given.
//
// It is read-only: it parses and prints, and downloads or builds nothing.
package main

import (
	"flag"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// buildConfig mirrors configs/config.yaml's shape.
type buildConfig struct {
	Index struct {
		Organization string `yaml:"organization"`
		Project      string `yaml:"project"`
		Feed         string `yaml:"feed"`
		Package      string `yaml:"package"`
	} `yaml:"index"`
	Telemetry struct {
		Host   string `yaml:"host"`
		SiteID int    `yaml:"siteId"`
	} `yaml:"telemetry"`
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	fs := flag.NewFlagSet("readconfig", flag.ContinueOnError)
	index := fs.Bool("index", false, "print INDEX_ORG/INDEX_PROJECT/INDEX_FEED/INDEX_PACKAGE as shell assignments")
	telemetry := fs.Bool("telemetry", false, "print TELEMETRY_HOST/TELEMETRY_SITEID as shell assignments")
	configPath := fs.String("file", "configs/config.yaml", "path to config.yaml")
	fs.Usage = printUsage
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if !*index && !*telemetry {
		fmt.Fprintln(os.Stderr, "error: --index or --telemetry is required")
		printUsage()
		return 2
	}

	b, err := os.ReadFile(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		return 1
	}
	var cfg buildConfig
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		fmt.Fprintf(os.Stderr, "error: invalid %s: %v\n", *configPath, err)
		return 1
	}

	if *index {
		fmt.Printf("INDEX_ORG=%q\n", cfg.Index.Organization)
		fmt.Printf("INDEX_PROJECT=%q\n", cfg.Index.Project)
		fmt.Printf("INDEX_FEED=%q\n", cfg.Index.Feed)
		fmt.Printf("INDEX_PACKAGE=%q\n", cfg.Index.Package)
	}
	if *telemetry {
		fmt.Printf("TELEMETRY_HOST=%q\n", cfg.Telemetry.Host)
		fmt.Printf("TELEMETRY_SITEID=%d\n", cfg.Telemetry.SiteID)
	}
	return 0
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "usage: readconfig [--index] [--telemetry] [--file path]")
}
