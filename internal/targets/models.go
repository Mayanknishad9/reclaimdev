package targets

import (
	"os"
	"path/filepath"
)

// Models are never part of all-caches: deleting them must be asked for by name.
var modelTargets = []Target{
	{Name: "huggingface", Kind: "model", Paths: func() []string {
		hfHome := first(os.Getenv("HF_HOME"), filepath.Join(first(os.Getenv("XDG_CACHE_HOME"), filepath.Join(home(), ".cache")), "huggingface"))
		return []string{first(os.Getenv("HF_HUB_CACHE"), filepath.Join(hfHome, "hub"))}
	}},
	{Name: "ollama", Kind: "model", Paths: func() []string {
		return []string{first(os.Getenv("OLLAMA_MODELS"), filepath.Join(home(), ".ollama", "models")), "/usr/share/ollama/.ollama/models"}
	}},
	{Name: "lmstudio", Kind: "model", Paths: func() []string {
		return []string{filepath.Join(home(), ".lmstudio", "models"), filepath.Join(home(), ".cache", "lm-studio", "models")}
	}},
}
