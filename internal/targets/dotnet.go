package targets

import (
	"os"
	"path/filepath"
)

var dotnetTargets = []Target{
	{Name: "nuget", Kind: "cache", Clean: []string{"dotnet", "nuget", "locals", "global-packages", "--clear"}, Env: "NUGET_PACKAGES", Paths: func() []string {
		return []string{first(os.Getenv("NUGET_PACKAGES"), filepath.Join(home(), ".nuget", "packages"))}
	}},
}
