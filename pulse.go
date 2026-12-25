// Package pulse provides the FasoHub Laravel Go port of laravel/pulse.
package pulse

// Version is the current semantic version of the package.
const Version = "0.1.0-dev"

// PackageInfo describes the package metadata and Laravel PHP reference.
type PackageInfo struct {
	Name         string
	Version      string
	PHPReference string
	Target       string
}

// Info returns the static metadata for this FasoHub package.
func Info() PackageInfo {
	return PackageInfo{
		Name:         "pulse-go",
		Version:      Version,
		PHPReference: "laravel/pulse",
		Target:       "laravel-go",
	}
}
