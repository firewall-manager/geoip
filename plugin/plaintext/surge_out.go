// surge_out.go Surge 规则集输出插件
// 扩展 TextOut 类型以支持 Surge 规则集格式的输出
package plaintext

import (
	"encoding/json"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// TypeSurgeRuleSetOut Surge 规则集输出插件类型标识符
	TypeSurgeRuleSetOut = "surgeRuleSet"
	// DescSurgeRuleSetOut Surge 规则集输出插件描述
	DescSurgeRuleSetOut = "Convert data to Surge RuleSet"
)

func init() {
	// 注册 Surge 规则集输出转换器配置创建器
	// 该插件扩展了 TextOut 类型，通过调用 newTextOut 创建转换器实例
	// 实际的文件序列化逻辑在 common_out.go 的 marshalBytesForSurgeRuleSetOut 方法中实现
	lib.RegisterOutputConfigCreator(TypeSurgeRuleSetOut, func(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
		return newTextOut(TypeSurgeRuleSetOut, DescSurgeRuleSetOut, action, data)
	})
	// 注册 Surge 规则集输出转换器
	lib.RegisterOutputConverter(TypeSurgeRuleSetOut, &TextOut{
		Description: DescSurgeRuleSetOut,
	})
}
