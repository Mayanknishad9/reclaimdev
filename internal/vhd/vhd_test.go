package vhd

import (
	"strings"
	"testing"
)

func TestSteps(t *testing.T) {
	d := []Disk{{Name: "Ubuntu", Path: `C:\it's\ext4.vhdx`}}
	opt := strings.Join(Steps(d, true), "\n")
	if !strings.Contains(opt, `Optimize-VHD -Path 'C:\it''s\ext4.vhdx' -Mode Full`) || !strings.HasPrefix(opt, "wsl --shutdown") {
		t.Errorf("optimize steps:\n%s", opt)
	}
	dp := strings.Join(Steps(d, false), "\n")
	for _, want := range []string{`select vdisk file="C:\it's\ext4.vhdx"`, "attach vdisk readonly", "compact vdisk", "detach vdisk"} {
		if !strings.Contains(dp, want) {
			t.Errorf("diskpart steps missing %q:\n%s", want, dp)
		}
	}
}

// PowerShell also ends a single-quoted string at a typographic quote.
func TestOptimizeCmdEscapesTypographicQuotes(t *testing.T) {
	got := optimizeCmd(Disk{Path: "C:\\O\u2019Brien\\\u2018a\u201ab\u201b\\ext4.vhdx"})
	want := "Optimize-VHD -Path 'C:\\O\u2019\u2019Brien\\\u2018\u2018a\u201a\u201ab\u201b\u201b\\ext4.vhdx' -Mode Full"
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestIsDocker(t *testing.T) {
	for name, want := range map[string]bool{"docker-desktop": true, "docker-desktop-data": true, "docker-desktop-backup": false, "Ubuntu": false} {
		if isDocker(name) != want {
			t.Errorf("isDocker(%q) = %v", name, !want)
		}
	}
}
