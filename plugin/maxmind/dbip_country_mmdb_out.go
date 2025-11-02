// dbip_country_mmdb_out.go DB-IP Country MMDB 输出插件
// 扩展 GeoLite2CountryMMDBOut 类型以支持 DB-IP Country MMDB 数据库格式的输出
package maxmind

import (
	"encoding/json"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// TypeDBIPCountryMMDBOut 插件类型标识符
	TypeDBIPCountryMMDBOut = "dbipCountryMMDB"
	// DescDBIPCountryMMDBOut 插件描述
	DescDBIPCountryMMDBOut = "Convert data to DB-IP country mmdb database format"
)

func init() {
	// 注册 DB-IP Country MMDB 输出转换器配置创建器
	// 该插件扩展了 GeoLite2CountryMMDBOut 类型，通过调用 newGeoLite2CountryMMDBOut 创建转换器实例
	// 实际的文件序列化逻辑在 maxmind_country_mmdb_out.go 的 Output 和 marshalData 方法中实现
	// DB-IP 格式与 GeoLite2 格式类似，但支持更多语言（包括 fa、ko 等）
	lib.RegisterOutputConfigCreator(TypeDBIPCountryMMDBOut, func(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
		return newGeoLite2CountryMMDBOut(TypeDBIPCountryMMDBOut, DescDBIPCountryMMDBOut, action, data)
	})
	// 注册 DB-IP Country MMDB 输出转换器
	lib.RegisterOutputConverter(TypeDBIPCountryMMDBOut, &GeoLite2CountryMMDBOut{
		Description: DescDBIPCountryMMDBOut,
	})
}
