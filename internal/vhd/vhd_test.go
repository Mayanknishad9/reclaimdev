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
