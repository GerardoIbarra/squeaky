package cleaner

import "os/exec"

// PackageManager represents the detected system package manager.
type PackageManager string

const (
	PackageManagerPacman  PackageManager = "pacman"
	PackageManagerApt     PackageManager = "apt"
	PackageManagerUnknown PackageManager = "unknown"
)

// LookPath checks for an executable in PATH.
// It is a package-level variable so tests can replace it with a fake.
var LookPath = exec.LookPath

// DetectPackageManager identifies the system's package manager.
func DetectPackageManager() PackageManager {
	if _, err := LookPath("pacman"); err == nil {
		return PackageManagerPacman
	}
	if _, err := LookPath("apt-get"); err == nil {
		return PackageManagerApt
	}
	return PackageManagerUnknown
}
