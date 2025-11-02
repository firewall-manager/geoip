// merge.go 合并命令
// 从标准输入读取纯文本格式的 IP 和 CIDR，合并后输出到标准输出
package main

import (
	"log"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
	"github.com/Loyalsoldier/geoip/plugin/special"
	"github.com/spf13/cobra"
)

func init() {
	// 将 merge 命令添加到根命令
	rootCmd.AddCommand(mergeCmd)
	// 定义仅输出特定 IP 类型的参数选项
	mergeCmd.PersistentFlags().StringP("onlyiptype", "t", "", "The only IP type to output, available options: \"ipv4\", \"ipv6\"")
}

// mergeCmd 合并命令，从标准输入读取数据并输出到标准输出
var mergeCmd = &cobra.Command{
	Use:     "merge",
	Aliases: []string{"m"},
	Short:   "Merge plaintext IP & CIDR from standard input, then print to standard output",
	// Run 执行合并命令的逻辑
	// 内部流程：
	// 1. 获取 IP 类型过滤参数（--onlyiptype 或 -t）
	// 2. 规范化参数（转换为小写，去除空格）
	// 3. 验证参数有效性（必须为空、"ipv4" 或 "ipv6"）
	// 4. 创建新的转换实例
	// 5. 添加输入转换器（从标准输入读取纯文本格式的 IP/CIDR）
	// 6. 添加输出转换器（输出到标准输出，可能包含 IP 类型过滤）
	// 7. 运行转换流程：
	//    - 从标准输入读取并解析 IP/CIDR 数据
	//    - 合并重复的 IP/CIDR
	//    - 根据过滤选项输出 IPv4 或 IPv6 或两者
	// 使用场景：用于合并、去重和格式化 IP/CIDR 列表
	Run: func(cmd *cobra.Command, args []string) {
		// 获取 IP 类型过滤参数（可选）
		// 支持的值：""（不过滤）、"ipv4"（仅 IPv4）、"ipv6"（仅 IPv6）
		otype, _ := cmd.Flags().GetString("onlyiptype")
		// 规范化参数：转换为小写并去除首尾空格
		otype = strings.ToLower(strings.TrimSpace(otype))

		// 验证参数有效性
		// 如果参数不为空，必须是 "ipv4" 或 "ipv6" 之一
		if otype != "" && otype != "ipv4" && otype != "ipv6" {
			log.Fatal("invalid argument onlyiptype: ", otype)
		}

		// 创建新的转换实例
		instance, err := lib.NewInstance()
		if err != nil {
			log.Fatal(err)
		}

		// 添加输入转换器（从标准输入读取）
		// 会读取标准输入的纯文本格式 IP/CIDR，每行一个
		instance.AddInput(getInputForMerge())
		// 添加输出转换器（输出到标准输出）
		// 根据 otype 参数决定是否过滤 IP 类型
		instance.AddOutput(getOutputForMerge(otype))

		// 运行合并流程
		// 1. 从标准输入读取数据并添加到容器
		// 2. 自动合并重复的 IP/CIDR
		// 3. 根据过滤选项输出到标准输出
		if err := instance.Run(); err != nil {
			log.Fatal(err)
		}
	},
}

// getInputForMerge 获取用于合并的输入转换器（从标准输入读取）
func getInputForMerge() lib.InputConverter {
	return &special.Stdin{
		Type:        special.TypeStdin,
		Action:      lib.ActionAdd,
		Description: special.DescStdin,
		Name:        "temp",
	}
}

// getOutputForMerge 获取用于合并的输出转换器（输出到标准输出）
// otype: IP 类型过滤，可选值为 "ipv4"、"ipv6" 或空字符串（不过滤）
func getOutputForMerge(otype string) lib.OutputConverter {
	switch lib.IPType(otype) {
	case lib.IPv4:
		// 仅输出 IPv4
		return &special.Stdout{
			Type:        special.TypeStdout,
			Action:      lib.ActionOutput,
			Description: special.DescStdout,
			OnlyIPType:  lib.IPv4,
		}

	case lib.IPv6:
		// 仅输出 IPv6
		return &special.Stdout{
			Type:        special.TypeStdout,
			Action:      lib.ActionOutput,
			Description: special.DescStdout,
			OnlyIPType:  lib.IPv6,
		}

	default:
		// 输出所有类型（不过滤）
		return &special.Stdout{
			Type:        special.TypeStdout,
			Action:      lib.ActionOutput,
			Description: special.DescStdout,
		}
	}

}
