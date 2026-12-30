package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/AlonaBot/AlonaBot/plugintest"
	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/agent/hook"
	"github.com/AlonaBot/AlonaBot/sdk/rpc"
	"github.com/AlonaBot/AlonaBot/sdk/tool"
	"github.com/AlonaBot/alonabot-plugin-websearch"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider"
	"github.com/AlonaBot/alonabot-plugin-websearch/internal/provider/protocol"
)

// searchScenario 描述提供商的请求约定、模拟响应和预期正文。
type searchScenario struct {
	name, provider, method, path, body, content string
	keyless                                     bool
}

// TestWebSearch 通过真实 Core、SDK 工具与 Hook RPC 验证七种 HTTP 搜索协议。
func TestWebSearch(t *testing.T) {
	const pluginID = "alonabot-plugin-websearch"

	for _, scenario := range []searchScenario{
		{name: provider.Firecrawl, provider: provider.Firecrawl, method: http.MethodPost, path: "/v2/search", body: `{"success":true,"data":{"web":[{"title":"Source","url":"https://example.com/article","description":"Summary","markdown":"Full"}]},"warning":"Partial scrape"}`, content: "Full"},
		{name: provider.Tavily, provider: provider.Tavily, method: http.MethodPost, path: "/search", body: `{"results":[{"title":"Source","url":"https://example.com/article","content":"Summary","raw_content":"Full"}]}`, content: "Full"},
		{name: provider.DeepSeek, provider: provider.DeepSeek, method: http.MethodPost, path: "/v1/tools/search", body: `{"results":[{"title":"Source","url":"https://example.com/article","summary":"Summary","snippet":"Short","content":"Full"}]}`, content: "Full"},
		{name: provider.Bing, provider: provider.Bing, method: http.MethodGet, path: "/search.json", body: `{"search_metadata":{"status":"Success"},"organic_results":[{"title":"Source","link":"https://example.com/article","snippet":"Summary"}]}`, content: ""},
		{name: provider.Serper, provider: provider.Serper, method: http.MethodPost, path: "/search", body: `{"organic":[{"title":"Source","link":"https://example.com/article","snippet":"Summary"}]}`, content: ""},
		{name: provider.SearXNG, provider: provider.SearXNG, method: http.MethodGet, path: "/instance/search", body: `{"results":[{"title":"Source","url":"https://example.com/article","content":"Summary"}]}`, content: ""},
		{name: provider.AnySearch + "_keyless", provider: provider.AnySearch, method: http.MethodPost, path: "/v1/search", body: `{"code":0,"message":"success","data":{"results":[{"title":"Source","url":"https://example.com/article","snippet":"Summary","content":"Full"}]}}`, content: "Full", keyless: true},
		{name: provider.AnySearch, provider: provider.AnySearch, method: http.MethodPost, path: "/v1/search", body: `{"code":0,"message":"success","data":{"results":[{"title":"Source","url":"https://example.com/article","snippet":"Summary","content":"Full"}]}}`, content: "Full"},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			const query = "AlonaBot site:github.com 中文 & release"
			const key = "fixture-secret-key"
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != scenario.method || r.URL.Path != scenario.path {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				actual := ""
				if r.Method == http.MethodPost {
					var input map[string]string
					if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
						t.Error(err)
					}
					actual = input["query"]
					if scenario.provider == provider.Serper {
						actual = input["q"]
						if r.Header.Get("X-API-KEY") != key {
							t.Error("missing Serper key")
						}
					} else if scenario.keyless {
						if r.Header.Get("Authorization") != "" {
							t.Error("unexpected authorization header")
						}
					} else if r.Header.Get("Authorization") != "Bearer "+key {
						t.Error("missing bearer key")
					}
				} else {
					actual = r.URL.Query().Get("q")
					if scenario.provider == provider.Bing && (r.URL.Query().Get("api_key") != key || r.URL.Query().Get("engine") != provider.Bing) {
						t.Error("missing Bing engine or key")
					}
					if scenario.provider == provider.SearXNG && r.URL.Query().Get("format") != "json" {
						t.Error("missing SearXNG format")
					}
				}
				if actual != query {
					t.Errorf("query changed: %q", actual)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(scenario.body))
			}))
			defer server.Close()
			address, err := url.Parse(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			// 默认传输由整个测试进程共享，供应商场景须串行运行。
			original := http.DefaultTransport
			http.DefaultTransport = fixtureTransport{address: address, next: original}
			t.Cleanup(func() { http.DefaultTransport = original })
			p := websearch.New()

			p.Command("probe").Handle(func(c *sdk.CommandContext) error {
				tools, err := tool.List(c)
				if err != nil {
					return err
				}
				if len(tools) != 1 || tools[0].Name != pluginID+"/web_search" || tools[0].Effect != tool.ReadOnly {
					return fmt.Errorf("unexpected tool catalog: %+v", tools)
				}
				input, err := json.Marshal(map[string]string{"query": query})
				if err != nil {
					return err
				}
				output, err := tool.Invoke(c, pluginID+"/web_search", input)
				if err != nil {
					return err
				}
				var result protocol.Response
				if err := json.Unmarshal(output.Content, &result); err != nil {
					return err
				}
				if result.Provider != scenario.provider || result.Query != query || len(result.Results) != 1 || result.Results[0].Index != 1 || result.Results[0].Snippet != "Summary" || result.Results[0].Content != scenario.content {
					return fmt.Errorf("unexpected search result: %s", output.Content)
				}
				for iteration := 1; iteration <= 2; iteration++ {
					patch, err := rpc.JSON[hook.RequestInput, hook.RequestPatch](pluginID+"/agent.hook.beforerequest.websearch_citations").Call(c, hook.RequestInput{Meta: hook.Meta{Iteration: iteration}})
					if err != nil {
						return err
					}
					if len(patch.Injections) != 1 || patch.Injections[0].Text != "When using web search results to answer, cite the supporting source immediately after the relevant claim using a Markdown link. Use the source title and URL returned by the web search tool. Cite only sources that support the claim." || patch.Injections[0].Scope != hook.Request {
						return fmt.Errorf("unexpected citation injection: %+v", patch.Injections)
					}
				}
				return c.Reply("search and citation verified")
			})
			settings := map[string]any{"enabled": true, "provider": scenario.provider, "show_citations": true, "searxng_base_url": server.URL + "/instance"}
			if !scenario.keyless {
				settings[scenario.provider+"_api_keys"] = []map[string]string{{"api_key": key}}
			}
			config, err := json.Marshal(settings)
			if err != nil {
				t.Fatal(err)
			}
			h := plugintest.New(t).Plugin(p).Config(p, string(config)).Start()
			user := plugintest.User{ID: "search-user"}
			h.Text(plugintest.Private(user.ID), user, "/probe").RequireReply(t, "search and citation verified")
		})
	}
}

// fixtureTransport 将提供商请求发送给真实本地 HTTP 服务，保持路径、参数和调用上下文。
type fixtureTransport struct {
	address *url.URL
	next    http.RoundTripper
}

// RoundTrip 只替换目标主机，保留各提供商在公开工具链生成的请求。
func (f fixtureTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	copy := request.Clone(request.Context())
	address := *request.URL
	address.Scheme, address.Host = f.address.Scheme, f.address.Host
	copy.URL, copy.Host = &address, f.address.Host
	return f.next.RoundTrip(copy)
}
