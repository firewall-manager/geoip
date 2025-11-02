// json_in.go JSON 格式输入插件
// 扩展 TextIn 类型以支持从 JSON 文件中提取 IP/CIDR 数据
package plaintext

import (
	"encoding/json"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// TypeJSONIn JSON 输入插件类型标识符
	TypeJSONIn = "json"
	// DescJSONIn JSON 输入插件描述
	// 使用 JSON Path 语法从 JSON 文件中提取 IP/CIDR 数据
	DescJSONIn = "Convert JSON data to other formats"
)

func init() {
	// 注册 JSON 输入转换器配置创建器
	// 该插件扩展了 TextIn 类型，通过调用 newTextIn 创建转换器实例
	// 配置文件必须提供 jsonPath 参数，用于指定从 JSON 中提取数据的路径
	// 实际的文件解析逻辑在 common_in.go 的 scanFileForJSONIn 方法中实现
	lib.RegisterInputConfigCreator(TypeJSONIn, func(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
		return newTextIn(TypeJSONIn, DescJSONIn, action, data)
	})
	// 注册 JSON 输入转换器
	lib.RegisterInputConverter(TypeJSONIn, &TextIn{
		Description: DescJSONIn,
	})
}
