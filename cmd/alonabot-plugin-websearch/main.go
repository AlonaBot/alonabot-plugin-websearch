// alonabot-plugin-websearch 命令运行网页搜索插件。
package main

import (
	"github.com/AlonaBot/AlonaBot/sdk"
	plugin "github.com/AlonaBot/alonabot-plugin-websearch"
	"log/slog"
	"os"
)

// main 启动搜索插件，失败时记录完整原因并退出。
func main() {
	if err := sdk.Run(plugin.New()); err != nil {
		slog.Error("Web search plugin stopped", "error", err)
		os.Exit(1)
	}
}
