// list.go 列表命令
// 列出所有可用的输入和输出格式
package main

import (
	"github.com/Loyalsoldier/geoip/lib"
	"github.com/spf13/cobra"
)

func init() {
	// 将 list 命令添加到根命令
	rootCmd.AddCommand(listCmd)
}

// listCmd 列表命令，显示所有已注册的输入和输出格式转换器
var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"l", "ls"},
	Short:   "List all available input and output formats",
	// Run 执行列表命令的逻辑
	// 内部流程：
	// 1. 列出所有已注册的输入转换器（按字母顺序排序）
	//    - 显示每个转换器的名称和描述
	// 2. 打印空行
	// 3. 列出所有已注册的输出转换器（按字母顺序排序）
	//    - 显示每个转换器的名称和描述
	// 该命令用于查询当前系统支持的所有输入和输出格式
	Run: func(cmd *cobra.Command, args []string) {
		// 列出所有可用的输入格式转换器
		// 格式：- 转换器名称 (描述信息)
		lib.ListInputConverter()
		// 打印空行，分隔输入和输出格式列表
		println()
		// 列出所有可用的输出格式转换器
		// 格式：- 转换器名称 (描述信息)
		lib.ListOutputConverter()
	},
}
