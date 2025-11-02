// ipinfo_country_mmdb_in.go IPInfo Country MMDB 输入插件
// 扩展 GeoLite2CountryMMDBIn 类型以支持 IPInfo Country MMDB 数据库格式的输入
package maxmind

import (
	"encoding/json"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// TypeIPInfoCountryMMDBIn 插件类型标识符
	TypeIPInfoCountryMMDBIn = "ipinfoCountryMMDB"
	// DescIPInfoCountryMMDBIn 插件描述
	DescIPInfoCountryMMDBIn = "Convert IPInfo country mmdb database to other formats"
)

func init() {
	// 注册 IPInfo Country MMDB 输入转换器配置创建器
	// 该插件扩展了 GeoLite2CountryMMDBIn 类型，通过调用 newGeoLite2CountryMMDBIn 创建转换器实例
	// 实际的文件解析逻辑在 maxmind_country_mmdb_in.go 的 generateEntries 方法中实现
	// IPInfo 格式使用 ipInfoLite 结构解析记录，而非 geoip2.Country
	lib.RegisterInputConfigCreator(TypeIPInfoCountryMMDBIn, func(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
		return newGeoLite2CountryMMDBIn(TypeIPInfoCountryMMDBIn, DescIPInfoCountryMMDBIn, action, data)
	})
	// 注册 IPInfo Country MMDB 输入转换器
	lib.RegisterInputConverter(TypeIPInfoCountryMMDBIn, &GeoLite2CountryMMDBIn{
		Description: DescIPInfoCountryMMDBIn,
	})
}
