// convert.go 转换命令
// 根据配置文件将 geoip 数据从一种格式转换为另一种格式
package main

import (
	"log"

	"github.com/Loyalsoldier/geoip/lib"
	"github.com/spf13/cobra"
)

func init() {
	// 将 convert 命令添加到根命令
	rootCmd.AddCommand(convertCmd)
	// 定义配置文件参数，支持本地文件路径和远程 HTTP(S) URL
	convertCmd.PersistentFlags().StringP("config", "c", "config.json", "URI of the JSON format config file, support both local file path and remote HTTP(S) URL")
}

// convertCmd 转换命令，使用配置文件进行 geoip 数据格式转换
var convertCmd = &cobra.Command{
	Use:     "convert",
	Aliases: []string{"conv"},
	Short:   "Convert geoip data from one format to another by using config file",
	// Run 执行转换命令的逻辑
	// 内部流程：
	// 1. 从命令行参数获取配置文件路径（默认值为 "config.json"）
	// 2. 打印使用的配置文件路径
	// 3. 创建新的转换实例
	// 4. 从配置文件初始化实例（会加载输入和输出转换器配置）
	// 5. 运行完整的转换流程：
	//    - 执行所有输入转换器，从各种数据源读取 geoip 数据并添加到容器
	//    - 执行所有输出转换器，将容器中的数据转换为目标格式并输出
	// 6. 如果任何步骤失败，记录错误并退出程序
	Run: func(cmd *cobra.Command, args []string) {
		// 获取配置文件路径（支持 --config 或 -c 参数，默认为 "config.json"）
		configFile, _ := cmd.Flags().GetString("config")
		log.Println("Use config:", configFile)

		// 创建新的转换实例
		// 实例用于管理输入和输出转换器
		instance, err := lib.NewInstance()
		if err != nil {
			log.Fatal(err)
		}

		// 从配置文件初始化实例
		// 这会解析配置文件，创建并注册配置中指定的输入和输出转换器
		// 配置文件支持本地文件路径和远程 HTTP(S) URL
		if err := instance.InitConfig(configFile); err != nil {
			log.Fatal(err)
		}

		// 运行完整的转换流程
		// 1. 执行所有输入转换器：从各种数据源读取 geoip 数据
		// 2. 执行所有输出转换器：将数据转换为目标格式并输出
		if err := instance.Run(); err != nil {
			log.Fatal(err)
		}
	},
}
