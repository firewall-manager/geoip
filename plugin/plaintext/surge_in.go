// surge_in.go Surge 规则集输入插件
// 扩展 TextIn 类型以支持 Surge 规则集格式的输入
package plaintext

import (
	"encoding/json"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// TypeSurgeRuleSetIn Surge 规则集输入插件类型标识符
	TypeSurgeRuleSetIn = "surgeRuleSet"
	// DescSurgeRuleSetIn Surge 规则集输入插件描述
	// 仅处理 IP 和 CIDR 行
	DescSurgeRuleSetIn = "Convert Surge RuleSet to other formats (just processing IP & CIDR lines)"
)

func init() {
	// 注册 Surge 规则集输入转换器配置创建器
	// 该插件扩展了 TextIn 类型，通过调用 newTextIn 创建转换器实例
	// 实际的文件解析逻辑在 common_in.go 的 scanFileForSurgeRuleSetIn 方法中实现
	lib.RegisterInputConfigCreator(TypeSurgeRuleSetIn, func(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
		return newTextIn(TypeSurgeRuleSetIn, DescSurgeRuleSetIn, action, data)
	})
	// 注册 Surge 规则集输入转换器
	lib.RegisterInputConverter(TypeSurgeRuleSetIn, &TextIn{
		Description: DescSurgeRuleSetIn,
	})
}
