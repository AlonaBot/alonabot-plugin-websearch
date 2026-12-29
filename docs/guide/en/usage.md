# Using web search

[简体中文](../zh-CN/usage.md)

## Configure and search

Source builds require **component protocol 3.0**. Build the CLI from the SDK pinned in `go.mod`. Upgrade Core and all components together; protocol 2 packages cannot run on this Core.

Install and enable the plugin, turn on web search, select a provider and add its API keys. Updated WebUI versions also expose **Session Profile → AI → Web search**; both entries edit the same plugin configuration.

For Tavily:

```json
{
  "enabled": true,
  "provider": "tavily",
  "tavily_api_keys": [
    {"api_key": "your-tavily-api-key"}
  ]
}
```

Ask your agent: “Search for AlonaBot's latest release, summarize the changes and cite your sources.”

### Citations

The tool always returns sources. With both `enabled` and `show_citations` turned on, the hook registered with `BeforeAgentRequest()` adds a fixed rule to each model request starting with the first, asking the model to add Markdown source links after supported claims. The rule stays unchanged before and after searching; query-specific data remains in tool results.

[Configuration reference](../../reference/en/configuration.md)
