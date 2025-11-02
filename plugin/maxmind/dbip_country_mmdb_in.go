// dbip_country_mmdb_in.go DB-IP Country MMDB 输入插件
// 扩展 GeoLite2CountryMMDBIn 类型以支持 DB-IP Country MMDB 数据库格式的输入
package maxmind

import (
	"encoding/json"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// TypeDBIPCountryMMDBIn 插件类型标识符
	TypeDBIPCountryMMDBIn = "dbipCountryMMDB"
	// DescDBIPCountryMMDBIn 插件描述
	DescDBIPCountryMMDBIn = "Convert DB-IP country mmdb database to other formats"
)

func init() {
	// 注册 DB-IP Country MMDB 输入转换器配置创建器
	// 该插件扩展了 GeoLite2CountryMMDBIn 类型，通过调用 newGeoLite2CountryMMDBIn 创建转换器实例
	// 实际的文件解析逻辑在 maxmind_country_mmdb_in.go 的 generateEntries 方法中实现
	lib.RegisterInputConfigCreator(TypeDBIPCountryMMDBIn, func(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
		return newGeoLite2CountryMMDBIn(TypeDBIPCountryMMDBIn, DescDBIPCountryMMDBIn, action, data)
	})
	// 注册 DB-IP Country MMDB 输入转换器
	lib.RegisterInputConverter(TypeDBIPCountryMMDBIn, &GeoLite2CountryMMDBIn{
		Description: DescDBIPCountryMMDBIn,
	})
}
