//go:build windows

package vhd

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Supported reports whether compaction applies on this OS.
const Supported = true

// Find lists Docker Desktop disks and the ext4.vhdx of every registered WSL distro.
func Find() []Disk {
	var out []Disk
	seen := map[string]bool{}
	add := func(d Disk) {
		k := strings.ToLower(filepath.Clean(d.Path))
		if fi, err := os.Lstat(d.Path); err == nil && fi.Mode().IsRegular() && !seen[k] {
			seen[k] = true
			d.Size = fi.Size() // shortcut: logical size; a sparse VHDX can use less on disk
			out = append(out, d)
		}
	}
	if la := os.Getenv("LOCALAPPDATA"); la != "" {
		add(Disk{Name: "docker-desktop data", Path: filepath.Join(la, `Docker\wsl\disk\docker_data.vhdx`), Docker: true})
		add(Disk{Name: "docker-desktop data", Path: filepath.Join(la, `Docker\wsl\data\ext4.vhdx`), Docker: true})
	}
	lxss, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Lxss`, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return out
	}
	defer lxss.Close()
	ids, _ := lxss.ReadSubKeyNames(-1)
	for _, id := range ids {
		k, err := registry.OpenKey(lxss, id, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		base, _, _ := k.GetStringValue("BasePath")
		name, _, _ := k.GetStringValue("DistributionName")
		file, _, _ := k.GetStringValue("VhdFileName")
		k.Close()
		if base == "" {
			continue
		}
		if file == "" {
			file = "ext4.vhdx"
		}
		add(Disk{Name: name, Path: filepath.Join(strings.TrimPrefix(base, `\\?\`), file), Docker: strings.HasPrefix(name, "docker-desktop")})
	}
	return out
}

// IsAdmin reports whether the process runs elevated.
func IsAdmin() bool { return windows.GetCurrentProcessToken().IsElevated() }

// HasOptimizeVHD reports whether the Hyper-V PowerShell module is installed.
func HasOptimizeVHD() bool {
	return exec.Command("powershell", "-NoProfile", "-Command",
		"if (Get-Command Optimize-VHD -ErrorAction SilentlyContinue) { exit 0 } else { exit 1 }").Run() == nil
}

// Compact shuts down WSL and compacts each disk. Needs admin.
func Compact(disks []Disk, optimize bool, out io.Writer) error {
	run := func(name string, args ...string) error {
		cmd := exec.Command(name, args...)
		cmd.Stdout, cmd.Stderr = out, out
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		return nil
	}
	if err := run("wsl", "--shutdown"); err != nil {
		return err
	}
	if optimize {
		for _, d := range disks {
			if err := run("powershell", "-NoProfile", "-Command", optimizeCmd(d)); err != nil {
				return err
			}
		}
		return nil
	}
	f, err := os.CreateTemp("", "reclaimdev-diskpart-*.txt")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(diskpartScript(disks))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	// shortcut: diskpart stops at the first error, which can leave a disk attached read-only; a reboot or `detach vdisk` clears it.
	return run("diskpart", "/s", f.Name())
}
