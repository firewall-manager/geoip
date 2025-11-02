// clash_in.go Clash 规则集输入插件
// 扩展 TextIn 类型以支持 Clash 规则集格式的输入
package plaintext

import (
	"encoding/json"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// TypeClashRuleSetClassicalIn Clash 经典规则集输入插件类型标识符
	TypeClashRuleSetClassicalIn = "clashRuleSetClassical"
	// DescClashRuleSetClassicalIn Clash 经典规则集输入插件描述
	// 仅处理 IP 和 CIDR 行（格式：IP-CIDR,xxx 或 IP-CIDR6,xxx）
	DescClashRuleSetClassicalIn = "Convert classical type of Clash RuleSet to other formats (just processing IP & CIDR lines)"

	// TypeClashRuleSetIPCIDRIn Clash IP/CIDR 规则集输入插件类型标识符
	TypeClashRuleSetIPCIDRIn = "clashRuleSet"
	// DescClashRuleSetIPCIDRIn Clash IP/CIDR 规则集输入插件描述
	// 处理 YAML payload 列表中的 CIDR 字符串
	DescClashRuleSetIPCIDRIn = "Convert ipcidr type of Clash RuleSet to other formats"
)

func init() {
	// 注册 Clash 经典规则集输入转换器配置创建器
	// 该插件扩展了 TextIn 类型，通过调用 newTextIn 创建转换器实例
	// 实际的文件解析逻辑在 common_in.go 的 scanFileForClashClassicalRuleSetIn 方法中实现
	lib.RegisterInputConfigCreator(TypeClashRuleSetClassicalIn, func(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
		return newTextIn(TypeClashRuleSetClassicalIn, DescClashRuleSetClassicalIn, action, data)
	})
	// 注册 Clash 经典规则集输入转换器
	lib.RegisterInputConverter(TypeClashRuleSetClassicalIn, &TextIn{
		Description: DescClashRuleSetClassicalIn,
	})

	// 注册 Clash IP/CIDR 规则集输入转换器配置创建器
	// 该插件扩展了 TextIn 类型，通过调用 newTextIn 创建转换器实例
	// 实际的文件解析逻辑在 common_in.go 的 scanFileForClashIPCIDRRuleSetIn 方法中实现
	lib.RegisterInputConfigCreator(TypeClashRuleSetIPCIDRIn, func(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
		return newTextIn(TypeClashRuleSetIPCIDRIn, DescClashRuleSetIPCIDRIn, action, data)
	})
	// 注册 Clash IP/CIDR 规则集输入转换器
	lib.RegisterInputConverter(TypeClashRuleSetIPCIDRIn, &TextIn{
		Description: DescClashRuleSetIPCIDRIn,
	})
}
