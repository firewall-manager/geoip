// clash_out.go Clash 规则集输出插件
// 扩展 TextOut 类型以支持 Clash 规则集格式的输出
package plaintext

import (
	"encoding/json"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// TypeClashRuleSetClassicalOut Clash 经典规则集输出插件类型标识符
	TypeClashRuleSetClassicalOut = "clashRuleSetClassical"
	// DescClashRuleSetClassicalOut Clash 经典规则集输出插件描述
	// 输出格式：YAML 格式，包含 payload 列表，每个 CIDR 以 "IP-CIDR," 或 "IP-CIDR6," 开头
	DescClashRuleSetClassicalOut = "Convert data to classical type of Clash RuleSet"

	// TypeClashRuleSetIPCIDROut Clash IP/CIDR 规则集输出插件类型标识符
	TypeClashRuleSetIPCIDROut = "clashRuleSet"
	// DescClashRuleSetIPCIDROut Clash IP/CIDR 规则集输出插件描述
	// 输出格式：YAML 格式，包含 payload 列表，每个 CIDR 作为字符串
	DescClashRuleSetIPCIDROut = "Convert data to ipcidr type of Clash RuleSet"
)

func init() {
	// 注册 Clash 经典规则集输出转换器配置创建器
	// 该插件扩展了 TextOut 类型，通过调用 newTextOut 创建转换器实例
	// 实际的文件序列化逻辑在 common_out.go 的 marshalBytesForClashRuleSetClassicalOut 方法中实现
	lib.RegisterOutputConfigCreator(TypeClashRuleSetClassicalOut, func(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
		return newTextOut(TypeClashRuleSetClassicalOut, DescClashRuleSetClassicalOut, action, data)
	})
	// 注册 Clash 经典规则集输出转换器
	lib.RegisterOutputConverter(TypeClashRuleSetClassicalOut, &TextOut{
		Description: DescClashRuleSetClassicalOut,
	})

	// 注册 Clash IP/CIDR 规则集输出转换器配置创建器
	// 该插件扩展了 TextOut 类型，通过调用 newTextOut 创建转换器实例
	// 实际的文件序列化逻辑在 common_out.go 的 marshalBytesForClashRuleSetIPCIDROut 方法中实现
	lib.RegisterOutputConfigCreator(TypeClashRuleSetIPCIDROut, func(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
		return newTextOut(TypeClashRuleSetIPCIDROut, DescClashRuleSetIPCIDROut, action, data)
	})
	// 注册 Clash IP/CIDR 规则集输出转换器
	lib.RegisterOutputConverter(TypeClashRuleSetIPCIDROut, &TextOut{
		Description: DescClashRuleSetIPCIDROut,
	})
}
