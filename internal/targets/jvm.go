package targets

import (
	"os"
	"path/filepath"
)

var jvmTargets = []Target{
	{Name: "gradle-cache", Kind: "cache", Paths: func() []string {
		return []string{filepath.Join(first(os.Getenv("GRADLE_USER_HOME"), filepath.Join(home(), ".gradle")), "caches")}
	}},
	{Name: "maven", Kind: "cache", Paths: func() []string {
		return []string{filepath.Join(home(), ".m2", "repository")}
	}},
}
