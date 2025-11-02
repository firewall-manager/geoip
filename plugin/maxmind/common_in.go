// common_in.go MaxMind MMDB 输入插件的通用方法
// 提供 MaxMind、DB-IP 和 IPInfo MMDB 数据库的输入处理
package maxmind

import (
	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
)

var (
	// 默认 MMDB 文件路径
	defaultGeoLite2CountryMMDBFile = filepath.Join("./", "geolite2", "GeoLite2-Country.mmdb") // GeoLite2 Country 默认文件路径
	defaultDBIPCountryMMDBFile     = filepath.Join("./", "db-ip", "dbip-country-lite.mmdb")   // DB-IP Country 默认文件路径
	defaultIPInfoCountryMMDBFile   = filepath.Join("./", "ipinfo", "country.mmdb")            // IPInfo Country 默认文件路径
)

// newGeoLite2CountryMMDBIn 创建 MaxMind MMDB 输入转换器
// iType: 转换器类型（GeoLite2CountryMMDBIn、DBIPCountryMMDBIn 或 IPInfoCountryMMDBIn）
// iDesc: 转换器描述
// action: 操作类型（add 或 remove）
// data: JSON 配置数据，包含：
//   - uri: MMDB 文件 URI（可选，为空则使用默认路径）
//   - wantedList: 要处理的国家代码列表（可选）
//   - onlyIPType: 仅处理的 IP 类型（可选）
//
// 内部逻辑：
// 1. 解析 JSON 配置数据
// 2. 如果未指定 URI，根据转换器类型设置默认文件路径
// 3. 过滤和构建想要的列表映射表（用于过滤国家代码）
// 4. 创建并返回转换器实例
func newGeoLite2CountryMMDBIn(iType string, iDesc string, action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
	var tmp struct {
		URI        string     `json:"uri"`        // MMDB 文件 URI（本地路径或远程 URL）
		Want       []string   `json:"wantedList"` // 要处理的国家代码列表
		OnlyIPType lib.IPType `json:"onlyIPType"` // 仅处理的 IP 类型
	}

	// 解析 JSON 配置数据
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tmp); err != nil {
			return nil, err
		}
	}

	// 如果未指定 URI，根据转换器类型设置默认文件路径
	if tmp.URI == "" {
		switch iType {
		case TypeGeoLite2CountryMMDBIn:
			tmp.URI = defaultGeoLite2CountryMMDBFile

		case TypeDBIPCountryMMDBIn:
			tmp.URI = defaultDBIPCountryMMDBFile

		case TypeIPInfoCountryMMDBIn:
			tmp.URI = defaultIPInfoCountryMMDBFile
		}
	}

	// 过滤和构建想要的列表映射表
	wantList := make(map[string]bool)
	for _, want := range tmp.Want {
		// 转换为大写并去除空格
		if want = strings.ToUpper(strings.TrimSpace(want)); want != "" {
			wantList[want] = true
		}
	}

	return &GeoLite2CountryMMDBIn{
		Type:        iType,
		Action:      action,
		Description: iDesc,
		URI:         tmp.URI,
		Want:        wantList,
		OnlyIPType:  tmp.OnlyIPType,
	}, nil
}
