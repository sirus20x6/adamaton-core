package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// localModelProbeTimeout bounds the discovery RPC. Two seconds is enough
// for a healthy local vLLM and short enough that delegator-mcp startup
// doesn't stall when the endpoint is down.
const localModelProbeTimeout = 2 * time.Second

// localModelsURL returns the OpenAI-compatible /v1/models URL to probe for
// the list of models the local serving stack has loaded. Resolution order:
//
//  1. GOGENTS_VLLM_MODELS_URL — explicit override
//  2. ${GEMINI_API_BASE}/vllm/v1/models — most users with the proxy stack
//  3. http://127.0.0.1:19456/vllm/v1/models — fallback to the conventional
//     CCSAVER proxy port
//
// The /vllm path prefix is present on this stack because the proxy
// multiplexes; setups without that prefix should set
// GOGENTS_VLLM_MODELS_URL=http://host:port/v1/models explicitly.
func localModelsURL() string {
	if u := os.Getenv("GOGENTS_VLLM_MODELS_URL"); u != "" {
		return u
	}
	if base := os.Getenv("GEMINI_API_BASE"); base != "" {
		return base + "/vllm/v1/models"
	}
	return "http://127.0.0.1:19456/vllm/v1/models"
}

// modelsResponse matches the OpenAI /v1/models payload — vLLM serves
// the same shape, as do most local-LLM proxies.
type modelsResponse struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
}

// ProbeLocalModels asks the configured /v1/models endpoint for the list
// of models the local serving stack has loaded. Returns model IDs in the
// order the server reported them — the first ID is taken as "the default"
// when the caller didn't pin one explicitly.
//
// Best-effort: a network failure returns (nil, err); the caller should
// log and fall back to letting the CLI use its own config.
func ProbeLocalModels(ctx context.Context, url string) ([]string, error) {
	if url == "" {
		return nil, fmt.Errorf("models URL is empty")
	}
	cctx, cancel := context.WithTimeout(ctx, localModelProbeTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("models endpoint returned HTTP %d: %s", resp.StatusCode, string(body))
	}
	var mr modelsResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&mr); err != nil {
		return nil, fmt.Errorf("decode models response: %w", err)
	}
	out := make([]string, 0, len(mr.Data))
	for _, m := range mr.Data {
		if m.ID != "" {
			out = append(out, m.ID)
		}
	}
	return out, nil
}
