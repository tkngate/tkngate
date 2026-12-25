package proxy

import (
	"net/http"
	"strings"

	"tkngate/internal/budget"
	"tkngate/internal/config"
)

const (
	localKeyPrefix = "tkngate-sk-"
	cloudKeyPrefix = "tkngate-cloud-sk-"

	headerOriginalAuth = "X-Tkngate-Original-Auth"
	headerProvider     = "X-Tkngate-Provider"
	headerSessionID    = "X-Tkngate-Session-ID"
)

// isVirtualKey reports whether a token looks like a key issued by Tkngate,
// either locally (CLI / dashboard) or by the cloud control plane.
func isVirtualKey(token string) bool {
	return strings.HasPrefix(token, localKeyPrefix) || strings.HasPrefix(token, cloudKeyPrefix)
}

// clientVirtualKey finds the virtual key a client sent. OpenAI-style SDKs use
// "Authorization: Bearer", Anthropic SDKs use "x-api-key" and Google SDKs use
// "x-goog-api-key". Returns "" when none of them carries a virtual key.
func clientVirtualKey(h http.Header) string {
	candidates := []string{
		strings.TrimPrefix(h.Get("Authorization"), "Bearer "),
		h.Get("x-api-key"),
		h.Get("x-goog-api-key"),
	}
	for _, c := range candidates {
		if isVirtualKey(c) {
			return c
		}
	}
	return ""
}

// setProviderAuth replaces every credential on the request with the given
// provider's key. Clearing first matters: a key left over from the client or
// from another provider must never reach this upstream.
func setProviderAuth(h http.Header, provider, key string) {
	h.Del("Authorization")
	h.Del("x-api-key")
	h.Del("x-goog-api-key")

	if key == "" {
		return
	}

	switch {
	case provider == "anthropic":
		h.Set("x-api-key", key)
		h.Set("anthropic-version", "2023-06-01")
	case provider == "gemini" && !strings.Contains(config.Cfg.Providers["gemini"].BaseURL, "/openai"):
		h.Set("x-goog-api-key", key)
	default:
		h.Set("Authorization", "Bearer "+key)
	}
}

// stripInternalHeaders removes Tkngate's own headers so that virtual keys and
// session names are not disclosed to the upstream provider.
func stripInternalHeaders(h http.Header) {
	h.Del(headerOriginalAuth)
	h.Del(headerProvider)
	h.Del(headerSessionID)
}

// hasOwnKey reports whether the operator can call this provider directly.
func hasOwnKey(provider string) bool {
	return provider == "ollama" || config.Cfg.Providers[provider].APIKey != ""
}

// hasPooledKey reports whether the local donated pool can serve this provider.
func hasPooledKey(provider string) bool {
	if budget.GlobalLedger == nil {
		return false
	}
	nodes, err := budget.GlobalLedger.GetPoolNodes(provider)
	if err != nil {
		return false
	}
	for _, n := range nodes {
		if n.RemainingTokensQuota > 0 {
			return true
		}
	}
	return false
}

// providerAllowed applies a virtual key's comma-separated provider allow-list.
// An empty list means every provider is allowed.
func providerAllowed(allowList, provider string) bool {
	if allowList == "" {
		return true
	}
	for _, allowed := range strings.Split(allowList, ",") {
		if strings.TrimSpace(allowed) == provider {
			return true
		}
	}
	return false
}

// fallbackTarget describes where chat completions go when a provider is down.
type fallbackTarget struct {
	host, path, model string
}

var fallbackTargets = map[string]fallbackTarget{
	"anthropic": {"api.anthropic.com", "/v1/messages", "claude-sonnet-4-20250514"},
	"openai":    {"api.openai.com", "/v1/chat/completions", "gpt-4o"},
	"deepseek":  {"api.deepseek.com", "/v1/chat/completions", "deepseek-chat"},
	"kimi":      {"api.moonshot.cn", "/v1/chat/completions", "moonshot-v1-8k"},
	"groq":      {"api.groq.com", "/openai/v1/chat/completions", "llama3-8b-8192"},
}

// canFailOver reports whether a request may be re-sent to the fallback
// provider: we must know its endpoint, hold a key for it, and the caller's
// virtual key must be allowed to use it.
func canFailOver(from, to, allowList string) bool {
	_, known := fallbackTargets[to]
	return known && from != to && providerAllowed(allowList, to) && (hasOwnKey(to) || hasPooledKey(to))
}

// isChatPath reports whether a request is a chat request, the only kind peers serve.
func isChatPath(path string) bool {
	return strings.HasSuffix(path, "/chat/completions") || strings.HasSuffix(path, "/messages")
}
