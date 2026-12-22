// Package vhd finds WSL and Docker Desktop virtual disks and compacts them (Windows only).
package vhd

import (
	"fmt"
	"strings"
)

// Disk is one ext4.vhdx (or docker_data.vhdx) file.
type Disk struct {
	Name   string
	Path   string
	Size   int64
	Docker bool
}

func diskpartScript(disks []Disk) string {
	var b strings.Builder
	for _, d := range disks {
		fmt.Fprintf(&b, "select vdisk file=\"%s\"\nattach vdisk readonly\ncompact vdisk\ndetach vdisk\n", d.Path)
	}
	return b.String()
}

func optimizeCmd(d Disk) string {
	return fmt.Sprintf("Optimize-VHD -Path '%s' -Mode Full", psQuotes.Replace(d.Path))
}

// psQuotes doubles every character PowerShell accepts as a single quote.
var psQuotes = strings.NewReplacer("'", "''", "\u2018", "\u2018\u2018", "\u2019", "\u2019\u2019", "\u201a", "\u201a\u201a", "\u201b", "\u201b\u201b")

// Steps returns the commands Compact will run, for display.
func Steps(disks []Disk, optimize bool) []string {
	steps := []string{"wsl --shutdown"}
	if optimize {
		for _, d := range disks {
			steps = append(steps, "powershell -NoProfile -Command \""+optimizeCmd(d)+"\"")
		}
		return steps
	}
	steps = append(steps, "diskpart /s script.txt   # script.txt:")
	for _, l := range strings.Split(strings.TrimSpace(diskpartScript(disks)), "\n") {
		steps = append(steps, "    "+l)
	}
	return steps
}

// isDocker matches Docker Desktop's own distros, not user distros with a similar name.
func isDocker(name string) bool { return name == "docker-desktop" || name == "docker-desktop-data" }
