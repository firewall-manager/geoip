// lookup.go 查找命令
// 用于在指定的列表中查找 IP 或 CIDR 是否存在
package main

import (
	"bufio"
	"fmt"
	"log"
	"net/netip"
	"os"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
	"github.com/Loyalsoldier/geoip/plugin/maxmind"
	"github.com/Loyalsoldier/geoip/plugin/mihomo"
	"github.com/Loyalsoldier/geoip/plugin/plaintext"
	"github.com/Loyalsoldier/geoip/plugin/singbox"
	"github.com/Loyalsoldier/geoip/plugin/special"
	"github.com/Loyalsoldier/geoip/plugin/v2ray"
	"github.com/spf13/cobra"
)

// supportedInputFormats 支持的输入格式列表
var supportedInputFormats = map[string]bool{
	strings.ToLower("clashRuleSet"):          true, // Clash 规则集格式
	strings.ToLower("clashRuleSetClassical"): true, // Clash 经典规则集格式
	strings.ToLower("dbipCountryMMDB"):       true, // DB-IP Country MMDB 格式
	strings.ToLower("ipinfoCountryMMDB"):     true, // IPInfo Country MMDB 格式
	strings.ToLower("maxmindMMDB"):           true, // MaxMind MMDB 格式
	strings.ToLower("mihomoMRS"):             true, // Mihomo MRS 格式
	strings.ToLower("singboxSRS"):            true, // SingBox SRS 格式
	strings.ToLower("surgeRuleSet"):          true, // Surge 规则集格式
	strings.ToLower("text"):                  true, // 纯文本格式
	strings.ToLower("v2rayGeoIPDat"):         true, // V2Ray GeoIP.dat 格式
}

func init() {
	// 将 lookup 命令添加到根命令
	rootCmd.AddCommand(lookupCmd)

	// 定义输入格式参数（必填）
	lookupCmd.Flags().StringP("format", "f", "", "(Required) The input format. Available formats: text, v2rayGeoIPDat, maxmindMMDB, dbipCountryMMDB, ipinfoCountryMMDB, mihomoMRS, singboxSRS, clashRuleSet, clashRuleSetClassical, surgeRuleSet")
	// 定义输入文件 URI 参数（支持本地路径和远程 HTTP(S) URL，与 dir 互斥）
	lookupCmd.Flags().StringP("uri", "u", "", "URI of the input file, support both local file path and remote HTTP(S) URL. (Cannot be used with \"dir\" flag)")
	// 定义输入目录路径参数（目录中不带扩展名的文件名将作为列表名称，与 uri 互斥）
	lookupCmd.Flags().StringP("dir", "d", "", "Path to the input directory. The filename without extension will be as the name of the list. (Cannot be used with \"uri\" flag)")
	// 定义要搜索的列表名称（用逗号分隔）
	lookupCmd.Flags().StringSliceP("searchlist", "l", []string{}, "The lists to search from, separated by comma")

	// 标记 format 为必填参数
	lookupCmd.MarkFlagRequired("format")
	// 标记 uri 和 dir 中至少需要提供一个
	lookupCmd.MarkFlagsOneRequired("uri", "dir")
	// 标记 uri 和 dir 互斥（不能同时使用）
	lookupCmd.MarkFlagsMutuallyExclusive("uri", "dir")
	// 标记 dir 为目录路径
	lookupCmd.MarkFlagDirname("dir")
}

// lookupCmd 查找命令，用于在指定的列表中查找 IP 或 CIDR
var lookupCmd = &cobra.Command{
	Use:     "lookup",
	Aliases: []string{"find"},
	Short:   "Lookup if specified IP or CIDR is in specified lists",
	// 参数：0 或 1 个（0 个参数时进入 REPL 模式，1 个参数时为单次查找模式）
	Args: cobra.RangeArgs(0, 1),
	// Run 执行查找命令的逻辑
	// 支持两种运行模式：
	// 1. 单次查找模式（提供 1 个参数）：查找指定的 IP/CIDR 一次，输出结果并退出
	// 2. REPL 模式（不提供参数）：进入交互式循环，可以多次输入 IP/CIDR 进行查找
	//
	// 内部流程（两种模式共同的初始化步骤）：
	// 1. 验证输入格式参数是否在支持列表中
	// 2. 获取输入数据源（URI 或目录路径）
	// 3. 获取要搜索的列表名称（可选，为空则搜索所有列表）
	//
	// 单次查找模式流程：
	// 4. 验证输入的 IP/CIDR 是否有效
	// 5. 创建实例并配置输入/输出转换器
	// 6. 运行查找流程，输出结果（true/false 或匹配的列表名称）
	//
	// REPL 模式流程：
	// 4. 创建实例并加载数据到容器
	// 5. 进入交互式循环：
	//    - 提示用户输入 IP 或 CIDR
	//    - 读取用户输入
	//    - 处理退出命令（"exit"）
	//    - 验证输入有效性
	//    - 执行查找并输出结果
	//    - 继续下一次循环
	Run: func(cmd *cobra.Command, args []string) {
		// 验证输入格式
		format, _ := cmd.Flags().GetString("format")
		format = strings.ToLower(strings.TrimSpace(format))
		if _, found := supportedInputFormats[format]; !found {
			log.Fatal("unsupported input format")
		}

		// 设置列表名称
		name := "true"

		// 获取输入文件 URI
		uri, _ := cmd.Flags().GetString("uri")

		// 获取输入目录路径
		dir, _ := cmd.Flags().GetString("dir")

		// 获取要搜索的列表名称
		searchList, _ := cmd.Flags().GetStringSlice("searchlist")

		switch len(args) > 0 {
		case true: // 有查找参数，运行单次查找模式
			// 获取并规范化查找目标（IP 或 CIDR）
			search := strings.ToLower(strings.TrimSpace(args[0]))
			// 验证输入的 IP 或 CIDR 是否有效
			// 如果无效，输出 "false" 并退出
			if !isValidIPOrCIDR(search) {
				fmt.Println("false")
				return
			}

			// 创建新的转换实例
			instance, err := lib.NewInstance()
			if err != nil {
				log.Fatal(err)
			}

			// 添加输入转换器（根据格式从 URI 或目录读取数据）
			instance.AddInput(getInputForLookup(format, name, uri, dir))
			// 添加输出转换器（用于查找指定的 IP/CIDR）
			instance.AddOutput(getOutputForLookup(search, searchList...))

			// 运行完整的查找流程
			// 1. 加载输入数据到容器
			// 2. 在容器中查找指定的 IP/CIDR
			// 3. 输出查找结果（true/false 或匹配的列表名称）
			if err := instance.Run(); err != nil {
				log.Fatal(err)
			}

		case false: // 没有查找参数，运行 REPL（交互式）模式
			// 创建新的转换实例
			instance, err := lib.NewInstance()
			if err != nil {
				log.Fatal(err)
			}
			// 添加输入转换器（根据格式从 URI 或目录读取数据）
			instance.AddInput(getInputForLookup(format, name, uri, dir))

			// 创建容器并运行输入处理（一次性加载所有数据）
			// 这样在交互式循环中就可以复用已加载的数据，提高效率
			container := lib.NewContainer()
			if err := instance.RunInput(container); err != nil {
				log.Fatal(err)
			}

			// 进入交互式循环（Read-Eval-Print Loop）
			fmt.Println(`Enter IP or CIDR (type "exit" to quit):`)
			fmt.Print(">> ")

			// 使用扫描器从标准输入读取用户输入
			scanner := bufio.NewScanner(os.Stdin)
			for scanner.Scan() {
				// 获取并规范化用户输入
				search := strings.ToLower(strings.TrimSpace(scanner.Text()))
				// 跳过空行（只打印提示符）
				if search == "" {
					fmt.Println()
					fmt.Print(">> ")
					continue
				}
				// 检查退出命令（支持 "exit" 或带引号的 "exit"）
				if search == "exit" || search == `"exit"` {
					break
				}

				// 验证输入的 IP 或 CIDR 是否有效
				// 如果无效，输出 "false" 并继续下一次循环
				if !isValidIPOrCIDR(search) {
					fmt.Println("false")
					fmt.Println()
					fmt.Print(">> ")
					continue
				}

				// 重置输出转换器列表，准备新的查找
				instance.ResetOutput()
				// 添加新的查找输出转换器（使用当前输入的 IP/CIDR）
				instance.AddOutput(getOutputForLookup(search, searchList...))

				// 运行输出处理（执行查找）
				// 在已加载的容器中查找，不需要重新加载数据
				if err := instance.RunOutput(container); err != nil {
					log.Fatal(err)
				}

				// 打印空行和提示符，准备下一次输入
				fmt.Println()
				fmt.Print(">> ")
			}
			// 检查扫描器是否有错误（如输入流关闭等）
			if err := scanner.Err(); err != nil {
				log.Fatal(err)
			}
		}
	},
}

// isValidIPOrCIDR 检查输入是否为有效的 IP 地址或 CIDR 表示法
func isValidIPOrCIDR(search string) bool {
	if search == "" {
		return false
	}

	var err error
	switch strings.Contains(search, "/") {
	case true: // 包含 "/"，可能是 CIDR
		_, err = netip.ParsePrefix(search)
	case false: // 不包含 "/"，可能是 IP 地址
		_, err = netip.ParseAddr(search)
	}

	return err == nil
}

// getInputForLookup 根据格式获取用于查找的输入转换器
func getInputForLookup(format, name, uri, dir string) lib.InputConverter {
	var input lib.InputConverter

	switch strings.ToLower(format) {
	case strings.ToLower(maxmind.TypeGeoLite2CountryMMDBIn):
		input = &maxmind.GeoLite2CountryMMDBIn{
			Type:        maxmind.TypeGeoLite2CountryMMDBIn,
			Action:      lib.ActionAdd,
			Description: maxmind.DescGeoLite2CountryMMDBIn,
			URI:         uri,
		}

	case strings.ToLower(maxmind.TypeDBIPCountryMMDBIn):
		input = &maxmind.GeoLite2CountryMMDBIn{
			Type:        maxmind.TypeDBIPCountryMMDBIn,
			Action:      lib.ActionAdd,
			Description: maxmind.DescDBIPCountryMMDBIn,
			URI:         uri,
		}

	case strings.ToLower(maxmind.TypeIPInfoCountryMMDBIn):
		input = &maxmind.GeoLite2CountryMMDBIn{
			Type:        maxmind.TypeIPInfoCountryMMDBIn,
			Action:      lib.ActionAdd,
			Description: maxmind.DescIPInfoCountryMMDBIn,
			URI:         uri,
		}

	case strings.ToLower(mihomo.TypeMRSIn):
		input = &mihomo.MRSIn{
			Type:        mihomo.TypeMRSIn,
			Action:      lib.ActionAdd,
			Description: mihomo.DescMRSIn,
			Name:        name,
			URI:         uri,
			InputDir:    dir,
		}

	case strings.ToLower(singbox.TypeSRSIn):
		input = &singbox.SRSIn{
			Type:        singbox.TypeSRSIn,
			Action:      lib.ActionAdd,
			Description: singbox.DescSRSIn,
			Name:        name,
			URI:         uri,
			InputDir:    dir,
		}

	case strings.ToLower(v2ray.TypeGeoIPDatIn):
		input = &v2ray.GeoIPDatIn{
			Type:        v2ray.TypeGeoIPDatIn,
			Action:      lib.ActionAdd,
			Description: v2ray.DescGeoIPDatIn,
			URI:         uri,
		}

	case strings.ToLower(plaintext.TypeTextIn):
		input = &plaintext.TextIn{
			Type:        plaintext.TypeTextIn,
			Action:      lib.ActionAdd,
			Description: plaintext.DescTextIn,
			Name:        name,
			URI:         uri,
			InputDir:    dir,
		}

	case strings.ToLower(plaintext.TypeClashRuleSetIPCIDRIn):
		input = &plaintext.TextIn{
			Type:        plaintext.TypeClashRuleSetIPCIDRIn,
			Action:      lib.ActionAdd,
			Description: plaintext.DescClashRuleSetIPCIDRIn,
			Name:        name,
			URI:         uri,
			InputDir:    dir,
		}

	case strings.ToLower(plaintext.TypeClashRuleSetClassicalIn):
		input = &plaintext.TextIn{
			Type:        plaintext.TypeClashRuleSetClassicalIn,
			Action:      lib.ActionAdd,
			Description: plaintext.DescClashRuleSetClassicalIn,
			Name:        name,
			URI:         uri,
			InputDir:    dir,
		}

	case strings.ToLower(plaintext.TypeSurgeRuleSetIn):
		input = &plaintext.TextIn{
			Type:        plaintext.TypeSurgeRuleSetIn,
			Action:      lib.ActionAdd,
			Description: plaintext.DescSurgeRuleSetIn,
			Name:        name,
			URI:         uri,
			InputDir:    dir,
		}

	default:
		log.Fatal("unsupported input format")
	}

	return input
}

// getOutputForLookup 获取用于查找的输出转换器
// search: 要查找的 IP 或 CIDR
// searchList: 要搜索的列表名称（可选，为空则搜索所有列表）
func getOutputForLookup(search string, searchList ...string) lib.OutputConverter {
	return &special.Lookup{
		Type:        special.TypeLookup,
		Action:      lib.ActionOutput,
		Description: special.DescLookup,
		Search:      search,
		SearchList:  searchList,
	}
}
