package cli

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// opencodeConfigShape is the subset of opencode.json we read. Opencode's
// model arg uses the form "${providerKey}/${modelName}", and the
// providerKey is whatever the user named their entry in `provider:`.
// We have to read the config to find which provider's baseURL matches
// the local vLLM endpoint we probed for the model list.
type opencodeConfigShape struct {
	Provider map[string]struct {
		Options struct {
			BaseURL string `json:"baseURL"`
		} `json:"options"`
	} `json:"provider"`
}

// FindOpencodeProvider reads opencode's config (the standard locations,
// or $OPENCODE_CONFIG / $GOGENTS_OPENCODE_PROVIDER overrides) and
// returns the provider key whose baseURL is a prefix of the given
// modelsURL. Empty string when no match — caller should not prepend a
// provider prefix in that case (and opencode will use its own default).
//
// Match heuristic: a config baseURL is considered "the same endpoint"
// as our modelsURL when it is a string prefix of modelsURL. This works
// for the typical case (modelsURL = baseURL + "/models") and the
// CCSAVER-prefixed case (modelsURL = baseURL + "/v1/models"). When
// multiple providers match, the longest-prefix wins so a more specific
// path beats a shorter ancestor.
func FindOpencodeProvider(modelsURL string) string {
	if env := os.Getenv("GOGENTS_OPENCODE_PROVIDER"); env != "" {
		return env
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	candidates := []string{}
	if env := os.Getenv("OPENCODE_CONFIG"); env != "" {
		candidates = append(candidates, env)
	}
	candidates = append(candidates,
		filepath.Join(home, ".config", "opencode", "opencode.json"),
		filepath.Join(home, ".opencode", "opencode.json"),
	)

	target := normalizeLoopbackURL(modelsURL)
	for _, p := range candidates {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var cfg opencodeConfigShape
		if err := json.Unmarshal(b, &cfg); err != nil {
			continue
		}
		var bestKey string
		var bestLen int
		for key, prov := range cfg.Provider {
			base := prov.Options.BaseURL
			if base == "" {
				continue
			}
			normBase := normalizeLoopbackURL(base)
			if strings.HasPrefix(target, normBase) && len(normBase) > bestLen {
				bestKey = key
				bestLen = len(normBase)
			}
		}
		if bestKey != "" {
			return bestKey
		}
	}
	return ""
}

// normalizeLoopbackURL collapses localhost / 0.0.0.0 / ::1 / [::1] to
// 127.0.0.1 so a config baseURL written one way can match a probe URL
// written another. The MCP host environment supplies
// GEMINI_API_BASE=http://localhost:19456 while opencode.json holds
// http://127.0.0.1:19456 — both refer to the same socket but a naive
// string prefix would never match.
func normalizeLoopbackURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	host := parsed.Hostname()
	switch host {
	case "localhost", "::1", "0.0.0.0":
		host = "127.0.0.1"
	}
	if port := parsed.Port(); port != "" {
		parsed.Host = host + ":" + port
	} else {
		parsed.Host = host
	}
	return parsed.String()
}
