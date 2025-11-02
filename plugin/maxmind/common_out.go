// common_out.go MaxMind MMDB 输出插件的通用方法
// 提供 MaxMind、DB-IP 和 IPInfo MMDB 数据库的输出处理
package maxmind

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
	"github.com/oschwald/geoip2-golang"
	"github.com/oschwald/maxminddb-golang"
)

var (
	// 默认输出文件名和目录路径
	defaultGeoLite2CountryMMDBOutputName = "Country.mmdb" // 默认输出文件名

	defaultMaxmindOutputDir = filepath.Join("./", "output", "maxmind") // MaxMind 默认输出目录
	defaultDBIPOutputDir    = filepath.Join("./", "output", "db-ip")   // DB-IP 默认输出目录
	defaultIPInfoOutputDir  = filepath.Join("./", "output", "ipinfo")  // IPInfo 默认输出目录
)

// ipInfoLite IPInfo Lite 数据库记录结构
// 参考：https://ipinfo.io/lite
type ipInfoLite struct {
	ASN           string `maxminddb:"asn"`            // ASN 编号
	ASName        string `maxminddb:"as_name"`        // AS 名称
	ASDomain      string `maxminddb:"as_domain"`      // AS 域名
	Continent     string `maxminddb:"continent"`      // 大洲名称
	ContinentCode string `maxminddb:"continent_code"` // 大洲代码
	Country       string `maxminddb:"country"`        // 国家名称
	CountryCode   string `maxminddb:"country_code"`   // 国家代码
}

// newGeoLite2CountryMMDBOut 创建 MaxMind MMDB 输出转换器
// iType: 转换器类型（GeoLite2CountryMMDBOut、DBIPCountryMMDBOut 或 IPInfoCountryMMDBOut）
// iDesc: 转换器描述
// action: 操作类型（通常为 output）
// data: JSON 配置数据，包含：
//   - outputName: 输出文件名（可选，默认为 "Country.mmdb"）
//   - outputDir: 输出目录（可选，为空则使用默认目录）
//   - wantedList: 要输出的列表名称（可选）
//   - overwriteList: 覆盖列表名称（可选，这些列表会最后写入，覆盖前面的数据）
//   - excludedList: 要排除的列表名称（可选）
//   - onlyIPType: 仅输出的 IP 类型（可选）
//   - sourceMMDBURI: 源 MMDB 文件 URI（可选，用于获取额外信息如国家名称等）
//
// 内部逻辑：
// 1. 解析 JSON 配置数据
// 2. 如果未指定输出文件名，默认为 "Country.mmdb"
// 3. 如果未指定输出目录，根据转换器类型设置默认目录
// 4. 创建并返回转换器实例
func newGeoLite2CountryMMDBOut(iType string, iDesc string, action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
	var tmp struct {
		OutputName string     `json:"outputName"`     // 输出文件名
		OutputDir  string     `json:"outputDir"`      // 输出目录
		Want       []string   `json:"wantedList"`     // 要输出的列表名称
		Overwrite  []string   `json:"overwriteList"`  // 覆盖列表名称（这些列表会最后写入，覆盖前面的数据）
		Exclude    []string   `json:"excludedList"`   // 要排除的列表名称
		OnlyIPType lib.IPType `json:"onlyIPType"`     // 仅输出的 IP 类型

		SourceMMDBURI string `json:"sourceMMDBURI"` // 源 MMDB 文件 URI（用于获取额外信息）
	}

	// 解析 JSON 配置数据
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tmp); err != nil {
			return nil, err
		}
	}

	// 如果未指定输出文件名，使用默认值
	if tmp.OutputName == "" {
		tmp.OutputName = defaultGeoLite2CountryMMDBOutputName
	}

	// 如果未指定输出目录，根据转换器类型设置默认目录
	if tmp.OutputDir == "" {
		switch iType {
		case TypeGeoLite2CountryMMDBOut:
			tmp.OutputDir = defaultMaxmindOutputDir

		case TypeDBIPCountryMMDBOut:
			tmp.OutputDir = defaultDBIPOutputDir

		case TypeIPInfoCountryMMDBOut:
			tmp.OutputDir = defaultIPInfoOutputDir
		}
	}

	return &GeoLite2CountryMMDBOut{
		Type:        iType,
		Action:      action,
		Description: iDesc,
		OutputName:  tmp.OutputName,
		OutputDir:   tmp.OutputDir,
		Want:        tmp.Want,
		Overwrite:   tmp.Overwrite,
		Exclude:     tmp.Exclude,
		OnlyIPType:  tmp.OnlyIPType,

		SourceMMDBURI: tmp.SourceMMDBURI,
	}, nil
}

// GetExtraInfo 从源 MMDB 文件中获取额外信息（如国家名称、大洲信息等）
//
// 内部逻辑：
// 1. 如果未指定源 MMDB URI，返回 nil（不获取额外信息）
// 2. 根据 URI 类型获取源 MMDB 文件内容（远程或本地）
// 3. 从字节数组创建 MMDB 数据库
// 4. 遍历所有网络，提取每个国家代码的额外信息：
//    - GeoLite2/DB-IP: 提取 Continent 和 Country 信息（包含多语言名称、GeoNameID 等）
//    - IPInfo: 提取 Continent、Country 等信息（清除 ASN 相关字段）
// 5. 将信息按国家代码组织到映射表中（每个国家代码只保存第一次遇到的记录）
// 6. 验证是否至少提取到一个国家的信息
// 7. 返回额外信息映射表
func (g *GeoLite2CountryMMDBOut) GetExtraInfo() (map[string]any, error) {
	// 如果未指定源 MMDB URI，返回 nil（不获取额外信息）
	if strings.TrimSpace(g.SourceMMDBURI) == "" {
		return nil, nil
	}

	var content []byte
	var err error
	// 根据 URI 类型获取文件内容
	switch {
	case strings.HasPrefix(strings.ToLower(g.SourceMMDBURI), "http://"), strings.HasPrefix(strings.ToLower(g.SourceMMDBURI), "https://"):
		// 远程 URL，从远程获取
		content, err = lib.GetRemoteURLContent(g.SourceMMDBURI)
	default:
		// 本地路径，从本地文件读取
		content, err = os.ReadFile(g.SourceMMDBURI)
	}
	if err != nil {
		return nil, err
	}

	// 从字节数组创建 MMDB 数据库
	db, err := maxminddb.FromBytes(content)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	// 创建额外信息映射表，键为国家代码
	infoList := make(map[string]any)
	// 获取所有网络（跳过别名网络）
	networks := db.Networks(maxminddb.SkipAliasedNetworks)
	// 遍历每个网络
	for networks.Next() {
		switch g.Type {
		case TypeGeoLite2CountryMMDBOut, TypeDBIPCountryMMDBOut:
			// GeoLite2 或 DB-IP 格式
			var record geoip2.Country
			_, err := networks.Network(&record)
			if err != nil {
				return nil, err
			}

			// 提取国家代码和额外信息（优先级：Country > RegisteredCountry > RepresentedCountry）
			switch {
			case strings.TrimSpace(record.Country.IsoCode) != "":
				countryCode := strings.ToUpper(strings.TrimSpace(record.Country.IsoCode))
				// 如果该国家代码尚未保存，保存 Continent 和 Country 信息
				if _, found := infoList[countryCode]; !found {
					infoList[countryCode] = geoip2.Country{
						Continent: record.Continent,
						Country:   record.Country,
					}
				}

			case strings.TrimSpace(record.RegisteredCountry.IsoCode) != "":
				countryCode := strings.ToUpper(strings.TrimSpace(record.RegisteredCountry.IsoCode))
				// 如果该国家代码尚未保存，保存 Continent 和 RegisteredCountry 信息
				if _, found := infoList[countryCode]; !found {
					infoList[countryCode] = geoip2.Country{
						Continent: record.Continent,
						Country:   record.RegisteredCountry,
					}
				}

			case strings.TrimSpace(record.RepresentedCountry.IsoCode) != "":
				countryCode := strings.ToUpper(strings.TrimSpace(record.RepresentedCountry.IsoCode))
				// 如果该国家代码尚未保存，保存 Continent 和 RepresentedCountry 信息
				if _, found := infoList[countryCode]; !found {
					infoList[countryCode] = geoip2.Country{
						Continent: record.Continent,
						Country: struct {
							Names             map[string]string `maxminddb:"names"`
							IsoCode           string            `maxminddb:"iso_code"`
							GeoNameID         uint              `maxminddb:"geoname_id"`
							IsInEuropeanUnion bool              `maxminddb:"is_in_european_union"`
						}{
							Names:             record.RepresentedCountry.Names,
							IsoCode:           record.RepresentedCountry.IsoCode,
							GeoNameID:         record.RepresentedCountry.GeoNameID,
							IsInEuropeanUnion: record.RepresentedCountry.IsInEuropeanUnion,
						},
					}
				}
			}

		case TypeIPInfoCountryMMDBOut:
			// IPInfo 格式
			var record ipInfoLite
			_, err := networks.Network(&record)
			if err != nil {
				return nil, err
			}
			countryCode := strings.ToUpper(strings.TrimSpace(record.CountryCode))
			// 如果该国家代码尚未保存，保存记录（清除 ASN 相关字段）
			if _, found := infoList[countryCode]; !found {
				record.ASN = ""
				record.ASName = ""
				record.ASDomain = ""
				infoList[countryCode] = record
			}

		default:
			return nil, lib.ErrNotSupportedFormat
		}

	}

	// 检查网络遍历是否有错误
	if networks.Err() != nil {
		return nil, networks.Err()
	}

	// 验证是否至少提取到一个国家的信息
	if len(infoList) == 0 {
		return nil, fmt.Errorf("❌ [type %s | action %s] no extra info found in the source MMDB file: %s", g.Type, g.Action, g.SourceMMDBURI)
	}

	return infoList, nil
}
