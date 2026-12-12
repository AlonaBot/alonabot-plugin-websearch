// Package example 登记问候命令，并按配置和会话语言回复。
package example

import (
	"github.com/AlonaBot/AlonaBot/sdk"
)

// New 创建独立插件并登记全部命令。
func New() *sdk.Plugin {
	p := sdk.NewPlugin()
	p.Command("hello").Menu().Description("Show a greeting").Handle(func(c *sdk.CommandContext) error {
		return c.Reply(c.T("hello", "recipient", c.Config().String("recipient")))
	})

	return p
}
