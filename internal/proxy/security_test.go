package proxy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tkngate/internal/config"
	"tkngate/internal/limiter"
	"tkngate/internal/tokenizer"
)

// recordingUpstream captures what would have been sent to a provider.
type recordingUpstream struct {
	requests []*http.Request
	respond  func(r *http.Request) int
}

func (u *recordingUpstream) RoundTrip(r *http.Request) (*http.Response, error) {
	u.requests = append(u.requests, r.Clone(r.Context()))
	code := http.StatusOK
	if u.respond != nil {
		code = u.respond(r)
	}
	return &http.Response{
		StatusCode: code,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{}`)),
	}, nil
}

func newSecuredProxy(t *testing.T, up *recordingUpstream) *proxyTransport {
	t.Helper()
	setupTestEnv(t)
	limiter.GlobalManager.Reset()
	config.Cfg.Server.AllowAnonymous = false
	config.Cfg.Providers = map[string]config.ProviderConfig{
		"openai":    {APIKey: "openai-key"},
		"deepseek":  {APIKey: "deepseek-key"},
		"anthropic": {APIKey: "anthropic-key"},
		"mistral":   {APIKey: "mistral-key"},
	}
	counter, _ := tokenizer.NewCounter()
	return &proxyTransport{Transport: up, Counter: counter}
}

func sendThrough(t *testing.T, p *proxyTransport, path string, headers map[string]string) *http.Response {
	t.Helper()
	req := httptest.NewRequest("POST", path, strings.NewReader(`{"model":"gpt-4o","messages":[{"role":"user","content":"hi"}]}`))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	Director(req)
	res, err := p.RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestRequestsWithoutAValidKeyAreRejected(t *testing.T) {
	cases := map[string]map[string]string{
		"no credentials":         nil,
		"some other key":         {"Authorization": "Bearer sk-something"},
		"session header only":    {"X-Tkngate-Session-ID": "s"},
		"unknown virtual key":    {"Authorization": "Bearer tkngate-sk-made-up"},
		"unknown key, anthropic": {"x-api-key": "tkngate-sk-made-up"},
		"unknown cloud key":      {"Authorization": "Bearer tkngate-cloud-sk-made-up"},
	}
	for name, headers := range cases {
		t.Run(name, func(t *testing.T) {
			up := &recordingUpstream{}
			res := sendThrough(t, newSecuredProxy(t, up), "/v1/chat/completions", headers)
			if res.StatusCode != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", res.StatusCode)
			}
			if len(up.requests) != 0 {
				t.Error("request reached the provider")
			}
		})
	}
}

func TestCloudKeyIsCheckedInCloudMode(t *testing.T) {
	up := &recordingUpstream{}
	p := newSecuredProxy(t, up)
	config.Cfg.Cloud.Enabled = true // no API URL, so validation must fail closed
	res := sendThrough(t, p, "/v1/chat/completions", map[string]string{"Authorization": "Bearer tkngate-cloud-sk-x"})
	if res.StatusCode != http.StatusUnauthorized || len(up.requests) != 0 {
		t.Errorf("status = %d, upstream calls = %d; want 401 and 0", res.StatusCode, len(up.requests))
	}
}

func TestAnonymousAccessIsRateLimited(t *testing.T) {
	up := &recordingUpstream{}
	p := newSecuredProxy(t, up)
	config.Cfg.Server.AllowAnonymous = true
	config.Cfg.RateLimit = config.RateLimitConfig{Enabled: true, RequestsPerMinute: 1, BurstSize: 1}
	first := sendThrough(t, p, "/v1/chat/completions", nil)
	second := sendThrough(t, p, "/v1/chat/completions", nil)
	if first.StatusCode != 200 || second.StatusCode != http.StatusTooManyRequests {
		t.Errorf("got %d then %d, want 200 then 429", first.StatusCode, second.StatusCode)
	}
}

func TestFailoverNeverSharesKeysBetweenProviders(t *testing.T) {
	keys := map[string]string{
		"api.openai.com":    "Bearer openai-key",
		"api.deepseek.com":  "Bearer deepseek-key",
		"api.anthropic.com": "anthropic-key",
	}
	for _, fallback := range []string{"deepseek", "anthropic", "mistral"} {
		t.Run(fallback, func(t *testing.T) {
			up := &recordingUpstream{respond: func(r *http.Request) int {
				if r.URL.Host == "api.openai.com" {
					return http.StatusServiceUnavailable
				}
				return http.StatusOK
			}}
			p := newSecuredProxy(t, up)
			config.Cfg.Server.AllowAnonymous = true
			config.Cfg.Budget.FallbackProvider = fallback
			sendThrough(t, p, "/v1/chat/completions", nil)

			for _, r := range up.requests {
				got := r.Header.Get("Authorization") + r.Header.Get("x-api-key")
				if got != keys[r.URL.Host] {
					t.Errorf("%s received credentials %q", r.URL.Host, got)
				}
			}
			wantCalls := 2
			if fallback == "mistral" { // no known failover endpoint
				wantCalls = 1
			}
			if len(up.requests) != wantCalls {
				t.Errorf("upstream calls = %d, want %d", len(up.requests), wantCalls)
			}
		})
	}
}

func TestNoFailoverWithoutAKeyOrPermission(t *testing.T) {
	newSecuredProxy(t, &recordingUpstream{})
	if canFailOver("openai", "deepseek", "openai") {
		t.Error("failover ignored the virtual key's provider restriction")
	}
	config.Cfg.Providers["deepseek"] = config.ProviderConfig{}
	if canFailOver("openai", "deepseek", "") {
		t.Error("failover allowed with no key for the fallback provider")
	}
}

func TestInternalHeadersDoNotReachTheProvider(t *testing.T) {
	up := &recordingUpstream{}
	p := newSecuredProxy(t, up)
	config.Cfg.Server.AllowAnonymous = true
	sendThrough(t, p, "/anthropic/v1/messages", map[string]string{
		"Authorization": "Bearer client-secret", "X-Tkngate-Session-ID": "s", "X-Tkngate-Original-Auth": "Bearer spoofed"})
	for name, values := range up.requests[0].Header {
		joined := strings.Join(values, " ")
		if strings.HasPrefix(name, "X-Tkngate") || strings.Contains(joined, "client-secret") {
			t.Errorf("provider received %s: %s", name, joined)
		}
	}
}
