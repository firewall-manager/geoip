// ipinfo_country_mmdb_out.go IPInfo Country MMDB 输出插件
// 扩展 GeoLite2CountryMMDBOut 类型以支持 IPInfo Country MMDB 数据库格式的输出
package maxmind

import (
	"encoding/json"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// TypeIPInfoCountryMMDBOut 插件类型标识符
	TypeIPInfoCountryMMDBOut = "ipinfoCountryMMDB"
	// DescIPInfoCountryMMDBOut 插件描述
	DescIPInfoCountryMMDBOut = "Convert data to IPInfo country mmdb database format"
)

func init() {
	// 注册 IPInfo Country MMDB 输出转换器配置创建器
	// 该插件扩展了 GeoLite2CountryMMDBOut 类型，通过调用 newGeoLite2CountryMMDBOut 创建转换器实例
	// 实际的文件序列化逻辑在 maxmind_country_mmdb_out.go 的 Output 和 marshalData 方法中实现
	// IPInfo 格式使用不同的记录结构（ipInfoLite），记录大小为 32（而非 28）
	lib.RegisterOutputConfigCreator(TypeIPInfoCountryMMDBOut, func(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
		return newGeoLite2CountryMMDBOut(TypeIPInfoCountryMMDBOut, DescIPInfoCountryMMDBOut, action, data)
	})
	// 注册 IPInfo Country MMDB 输出转换器
	lib.RegisterOutputConverter(TypeIPInfoCountryMMDBOut, &GeoLite2CountryMMDBOut{
		Description: DescIPInfoCountryMMDBOut,
	})
}
