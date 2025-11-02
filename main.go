// geoip 主程序入口
// 提供命令行工具用于合并、转换和查询各种格式的 geoip 数据中的 IP 和 CIDR
package main

import (
	"log"

	"github.com/spf13/cobra"
)

// rootCmd 根命令，定义程序的入口点和基本描述
var rootCmd = &cobra.Command{
	Use:   "geoip",
	Short: "geoip is a convenient tool to merge, convert and lookup IP & CIDR from various formats of geoip data.",
	// 完成选项：隐藏默认命令
	CompletionOptions: cobra.CompletionOptions{
		HiddenDefaultCmd: true,
	},
}

// main 主函数，程序的入口点
func main() {
	// 执行根命令，如果有错误则记录并退出
	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
