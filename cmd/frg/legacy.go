package main

import (
	"os"
	"sort"
	"strings"

	"github.com/rs/zerolog"
)

// The project was called forge before; its FORGE_* variables and forge.yaml
// keep working for now.

// legacyVars lists the FORGE_* variables that were found in the environment.
var legacyVars []string

// legacyEnv copies every FORGE_X variable to FRG_X unless FRG_X is set, so the
// rest of the program only reads FRG_*.
func legacyEnv() {
	for _, kv := range os.Environ() {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || !strings.HasPrefix(k, "FORGE_") {
			continue
		}
		legacyVars = append(legacyVars, k)
		if nk := "FRG_" + strings.TrimPrefix(k, "FORGE_"); os.Getenv(nk) == "" {
			os.Setenv(nk, v)
		}
	}
	sort.Strings(legacyVars)
}

// warnLegacy asks to rename old settings (not done in hooks, whose output
// reaches the pushing client).
func warnLegacy(log zerolog.Logger, cfgPath string) {
	if len(legacyVars) > 0 {
		log.Warn().Strs("vars", legacyVars).Msg("FORGE_* environment variables are deprecated; rename them to FRG_*")
	}
	if cfgPath == legacyConfig {
		log.Warn().Msg("forge.yaml is deprecated; rename it to frg.yaml")
	}
}

const legacyConfig = "forge.yaml"
