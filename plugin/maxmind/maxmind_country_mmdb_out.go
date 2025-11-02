// maxmind_country_mmdb_out.go MaxMind GeoLite2 Country MMDB 输出插件
// 将容器中的数据转换为 MaxMind GeoLite2 Country MMDB 数据库格式
package maxmind

import (
	"encoding/json"
	"log"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
	"github.com/oschwald/geoip2-golang"
)

const (
	// TypeGeoLite2CountryMMDBOut 插件类型标识符
	TypeGeoLite2CountryMMDBOut = "maxmindMMDB"
	// DescGeoLite2CountryMMDBOut 插件描述
	DescGeoLite2CountryMMDBOut = "Convert data to MaxMind mmdb database format"
)

func init() {
	// 注册 MaxMind MMDB 输出转换器配置创建器
	lib.RegisterOutputConfigCreator(TypeGeoLite2CountryMMDBOut, func(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
		return newGeoLite2CountryMMDBOut(TypeGeoLite2CountryMMDBOut, DescGeoLite2CountryMMDBOut, action, data)
	})
	// 注册 MaxMind MMDB 输出转换器
	lib.RegisterOutputConverter(TypeGeoLite2CountryMMDBOut, &GeoLite2CountryMMDBOut{
		Description: DescGeoLite2CountryMMDBOut,
	})
}

// GeoLite2CountryMMDBOut MaxMind MMDB 输出转换器结构
type GeoLite2CountryMMDBOut struct {
	Type        string       // 转换器类型
	Action      lib.Action   // 操作类型
	Description string       // 描述信息
	OutputName  string       // 输出文件名
	OutputDir   string       // 输出目录
	Want        []string     // 要输出的列表名称
	Overwrite   []string     // 覆盖列表名称（这些列表会最后写入，覆盖前面的数据）
	Exclude     []string     // 要排除的列表名称
	OnlyIPType  lib.IPType   // 仅输出的 IP 类型

	SourceMMDBURI string // 源 MMDB 文件 URI（用于获取额外信息）
}

func (g *GeoLite2CountryMMDBOut) GetType() string {
	return g.Type
}

func (g *GeoLite2CountryMMDBOut) GetAction() lib.Action {
	return g.Action
}

func (g *GeoLite2CountryMMDBOut) GetDescription() string {
	return g.Description
}

// Output 将容器中的数据输出为 MMDB 格式文件
//
// 内部逻辑：
// 1. 根据转换器类型设置数据库名称、描述和记录大小：
//    - GeoLite2: "GeoLite2-Country"，记录大小 28
//    - DB-IP: "DBIP-Country-Lite"，记录大小 28
//    - IPInfo: "IPInfo-Lite"，记录大小 32
// 2. 创建 MMDB 写入器，配置数据库类型、描述、记录大小等选项
// 3. 调用 GetExtraInfo 从源 MMDB 文件获取额外信息（如国家名称等，如果配置了源文件）
// 4. 调用 filterAndSortList 获取要输出的列表名称（已过滤和排序）
// 5. 遍历每个列表名称：
//    - 从容器中获取对应的条目
//    - 如果条目不存在，记录警告并跳过
//    - 调用 marshalData 将条目数据写入 MMDB 写入器
// 6. 如果至少写入了一个条目，调用 writeFile 将 MMDB 写入器内容写入文件
func (g *GeoLite2CountryMMDBOut) Output(container lib.Container) error {
	dbName := ""
	dbDesc := ""
	recordSize := 28 // 默认记录大小为 28

	// 根据转换器类型设置数据库名称、描述和记录大小
	switch g.Type {
	case TypeGeoLite2CountryMMDBOut:
		dbName = "GeoLite2-Country"
		dbDesc = "Customized GeoLite2 Country database"

	case TypeDBIPCountryMMDBOut:
		dbName = "DBIP-Country-Lite"
		dbDesc = "Customized DB-IP Country Lite database"

	case TypeIPInfoCountryMMDBOut:
		dbName = "IPInfo-Lite"
		dbDesc = "Customized IPInfo Lite database"
		recordSize = 32 // IPInfo 格式使用更大的记录大小
	}

	// 创建 MMDB 写入器
	writer, err := mmdbwriter.New(
		mmdbwriter.Options{
			DatabaseType:            dbName,                           // 数据库类型名称
			Description:             map[string]string{"en": dbDesc}, // 数据库描述（英文）
			RecordSize:              recordSize,                       // 记录大小（28 或 32）
			IncludeReservedNetworks: true,                            // 包含保留网络
		},
	)
	if err != nil {
		return err
	}

	// 从源 MMDB 文件获取额外信息（如果配置了源文件）
	extraInfo, err := g.GetExtraInfo()
	if err != nil {
		return err
	}

	// 获取要输出的列表名称（已过滤和排序）
	updated := false
	for _, name := range g.filterAndSortList(container) {
		// 从容器中获取条目
		entry, found := container.GetEntry(name)
		if !found {
			// 如果条目不存在，记录警告并跳过
			log.Printf("❌ entry %s not found\n", name)
			continue
		}

		// 将条目数据写入 MMDB 写入器
		if err := g.marshalData(writer, entry, extraInfo); err != nil {
			return err
		}

		updated = true
	}

	// 如果至少写入了一个条目，将 MMDB 写入器内容写入文件
	if updated {
		return g.writeFile(g.OutputName, writer)
	}

	return nil
}

// filterAndSortList 过滤和排序要输出的列表名称
//
// 注意：由于 MaxMind MMDB 文件格式的限制，当存在重复数据时，后面列表的 IP/CIDR 会覆盖前面列表的数据。
// 因此，在配置文件中编写 wantedList 和 overwriteList 时，请确保将最重要的列表名称放在最后。
// wantedList 中名称的顺序优先级高于 overwriteList 中的顺序。
//
// 内部逻辑：
// 1. 构建排除映射表：将排除列表转换为 map 以便快速查找
// 2. 如果指定了想要的列表（Want）：
//    - 遍历想要的列表，去除排除的列表
//    - 直接返回该列表（不包含其他列表）
// 3. 如果没有指定想要的列表：
//    - 构建覆盖映射表：将覆盖列表转换为 map 以便快速查找
//    - 遍历容器中的所有条目，去除排除列表和覆盖列表中的条目
//    - 对普通列表进行排序
//    - 将覆盖列表追加到最后（确保覆盖列表最后写入，覆盖前面的数据）
// 4. 返回最终列表
func (g *GeoLite2CountryMMDBOut) filterAndSortList(container lib.Container) []string {
	// 构建排除映射表，用于快速判断列表是否应被排除
	excludeMap := make(map[string]bool)
	for _, exclude := range g.Exclude {
		// 转换为大写并去除空格
		if exclude = strings.ToUpper(strings.TrimSpace(exclude)); exclude != "" {
			excludeMap[exclude] = true
		}
	}

	// 如果指定了想要的列表，使用该列表
	wantList := make([]string, 0, len(g.Want))
	for _, want := range g.Want {
		// 转换为大写并去除空格，同时排除在排除列表中的条目
		if want = strings.ToUpper(strings.TrimSpace(want)); want != "" && !excludeMap[want] {
			wantList = append(wantList, want)
		}
	}

	// 如果想要的列表不为空，直接返回（优先级最高）
	if len(wantList) > 0 {
		return wantList
	}

	// 如果没有指定想要的列表，处理覆盖列表和其他列表
	overwriteList := make([]string, 0, len(g.Overwrite))
	overwriteMap := make(map[string]bool)
	// 构建覆盖映射表
	for _, overwrite := range g.Overwrite {
		// 转换为大写并去除空格，同时排除在排除列表中的条目
		if overwrite = strings.ToUpper(strings.TrimSpace(overwrite)); overwrite != "" && !excludeMap[overwrite] {
			overwriteList = append(overwriteList, overwrite)
			overwriteMap[overwrite] = true
		}
	}

	// 遍历容器中的所有条目，获取普通列表（排除列表和覆盖列表中的条目）
	list := make([]string, 0, 300)
	for entry := range container.Loop() {
		name := entry.GetName()
		// 跳过排除列表和覆盖列表中的条目
		if excludeMap[name] || overwriteMap[name] {
			continue
		}
		list = append(list, name)
	}

	// 对普通列表进行排序
	slices.Sort(list)

	// 确保覆盖列表中的名称最后写入（追加到列表末尾）
	list = append(list, overwriteList...)

	return list
}

// marshalData 将条目数据序列化并写入 MMDB 写入器
//
// 内部逻辑：
// 1. 根据 OnlyIPType 配置从条目中提取 CIDR 列表
//    - 如果 OnlyIPType 为 IPv4，忽略 IPv6
//    - 如果 OnlyIPType 为 IPv6，忽略 IPv4
//    - 如果 OnlyIPType 为空，包含所有类型
// 2. 根据是否配置了源 MMDB URI 决定记录格式：
//    - 如果未配置源 MMDB URI：创建简单记录（仅包含国家代码）
//    - 如果配置了源 MMDB URI：从 extraInfo 中获取额外信息（国家名称、大洲信息等）
// 3. 根据转换器类型构建不同格式的记录：
//    - GeoLite2/DB-IP: 包含 country.iso_code（如果有额外信息，还包含 continent 和多语言名称）
//    - IPInfo: 包含 country_code（如果有额外信息，还包含 continent、country 等字段）
// 4. 遍历 CIDR 列表，将每个 CIDR 和对应的记录插入到 MMDB 写入器中
func (g *GeoLite2CountryMMDBOut) marshalData(writer *mmdbwriter.Tree, entry *lib.Entry, extraInfo map[string]any) error {
	// 根据 OnlyIPType 配置从条目中提取 CIDR 列表
	var entryCidr []string
	var err error
	switch g.OnlyIPType {
	case lib.IPv4:
		// 仅提取 IPv4 CIDR
		entryCidr, err = entry.MarshalText(lib.IgnoreIPv6)
	case lib.IPv6:
		// 仅提取 IPv6 CIDR
		entryCidr, err = entry.MarshalText(lib.IgnoreIPv4)
	default:
		// 提取所有类型的 CIDR
		entryCidr, err = entry.MarshalText()
	}
	if err != nil {
		return err
	}

	var record mmdbtype.DataType
	// 根据是否配置了源 MMDB URI 决定记录格式
	switch strings.TrimSpace(g.SourceMMDBURI) {
	case "": // 未配置源 MMDB URI，使用简单记录（仅包含国家代码）
		switch g.Type {
		case TypeGeoLite2CountryMMDBOut, TypeDBIPCountryMMDBOut:
			// GeoLite2 或 DB-IP 格式：简单记录（仅包含国家代码）
			record = mmdbtype.Map{
				"country": mmdbtype.Map{
					"iso_code": mmdbtype.String(entry.GetName()),
				},
			}

		case TypeIPInfoCountryMMDBOut:
			// IPInfo 格式：简单记录（仅包含国家代码）
			record = mmdbtype.Map{
				"country_code": mmdbtype.String(entry.GetName()),
			}

		default:
			return lib.ErrNotSupportedFormat
		}

	default: // 配置了源 MMDB URI，从 extraInfo 获取额外信息
		switch g.Type {
		case TypeGeoLite2CountryMMDBOut:
			info, found := extraInfo[entry.GetName()].(geoip2.Country)
			if !found {
				log.Printf("⚠️ [type %s | action %s] not found extra info for list %s\n", g.Type, g.Action, entry.GetName())

				record = mmdbtype.Map{
					"country": mmdbtype.Map{
						"iso_code": mmdbtype.String(entry.GetName()),
					},
				}
			} else if info.Continent.Code != "" {
				record = mmdbtype.Map{
					"continent": mmdbtype.Map{
						"names": mmdbtype.Map{
							"de":    mmdbtype.String(info.Continent.Names["de"]),
							"en":    mmdbtype.String(info.Continent.Names["en"]),
							"es":    mmdbtype.String(info.Continent.Names["es"]),
							"fr":    mmdbtype.String(info.Continent.Names["fr"]),
							"ja":    mmdbtype.String(info.Continent.Names["ja"]),
							"pt-BR": mmdbtype.String(info.Continent.Names["pt-BR"]),
							"ru":    mmdbtype.String(info.Continent.Names["ru"]),
							"zh-CN": mmdbtype.String(info.Continent.Names["zh-CN"]),
						},
						"code":       mmdbtype.String(info.Continent.Code),
						"geoname_id": mmdbtype.Uint32(info.Continent.GeoNameID),
					},
					"country": mmdbtype.Map{
						"names": mmdbtype.Map{
							"de":    mmdbtype.String(info.Country.Names["de"]),
							"en":    mmdbtype.String(info.Country.Names["en"]),
							"es":    mmdbtype.String(info.Country.Names["es"]),
							"fr":    mmdbtype.String(info.Country.Names["fr"]),
							"ja":    mmdbtype.String(info.Country.Names["ja"]),
							"pt-BR": mmdbtype.String(info.Country.Names["pt-BR"]),
							"ru":    mmdbtype.String(info.Country.Names["ru"]),
							"zh-CN": mmdbtype.String(info.Country.Names["zh-CN"]),
						},
						"iso_code":             mmdbtype.String(entry.GetName()),
						"geoname_id":           mmdbtype.Uint32(info.Country.GeoNameID),
						"is_in_european_union": mmdbtype.Bool(info.Country.IsInEuropeanUnion),
					},
				}
			} else {
				record = mmdbtype.Map{
					"country": mmdbtype.Map{
						"names": mmdbtype.Map{
							"de":    mmdbtype.String(info.Country.Names["de"]),
							"en":    mmdbtype.String(info.Country.Names["en"]),
							"es":    mmdbtype.String(info.Country.Names["es"]),
							"fr":    mmdbtype.String(info.Country.Names["fr"]),
							"ja":    mmdbtype.String(info.Country.Names["ja"]),
							"pt-BR": mmdbtype.String(info.Country.Names["pt-BR"]),
							"ru":    mmdbtype.String(info.Country.Names["ru"]),
							"zh-CN": mmdbtype.String(info.Country.Names["zh-CN"]),
						},
						"iso_code":             mmdbtype.String(entry.GetName()),
						"geoname_id":           mmdbtype.Uint32(info.Country.GeoNameID),
						"is_in_european_union": mmdbtype.Bool(info.Country.IsInEuropeanUnion),
					},
				}
			}

		case TypeDBIPCountryMMDBOut:
			// DB-IP 格式：从额外信息中获取完整记录
			info, found := extraInfo[entry.GetName()].(geoip2.Country)
			if !found {
				// 如果未找到额外信息，记录警告并使用简单记录
				log.Printf("⚠️ [type %s | action %s] not found extra info for list %s\n", g.Type, g.Action, entry.GetName())

				record = mmdbtype.Map{
					"country": mmdbtype.Map{
						"iso_code": mmdbtype.String(entry.GetName()),
					},
				}
			} else if info.Continent.Code != "" {
				// 如果有大洲代码，构建完整记录（包含大洲和国家信息，DB-IP 支持更多语言）
				record = mmdbtype.Map{
					"continent": mmdbtype.Map{
						"names": mmdbtype.Map{
							"de":    mmdbtype.String(info.Continent.Names["de"]),
							"en":    mmdbtype.String(info.Continent.Names["en"]),
							"es":    mmdbtype.String(info.Continent.Names["es"]),
							"fa":    mmdbtype.String(info.Continent.Names["fa"]),
							"fr":    mmdbtype.String(info.Continent.Names["fr"]),
							"ja":    mmdbtype.String(info.Continent.Names["ja"]),
							"ko":    mmdbtype.String(info.Continent.Names["ko"]),
							"pt-BR": mmdbtype.String(info.Continent.Names["pt-BR"]),
							"ru":    mmdbtype.String(info.Continent.Names["ru"]),
							"zh-CN": mmdbtype.String(info.Continent.Names["zh-CN"]),
						},
						"code":       mmdbtype.String(info.Continent.Code),
						"geoname_id": mmdbtype.Uint32(info.Continent.GeoNameID),
					},
					"country": mmdbtype.Map{
						"names": mmdbtype.Map{
							"de":    mmdbtype.String(info.Country.Names["de"]),
							"en":    mmdbtype.String(info.Country.Names["en"]),
							"es":    mmdbtype.String(info.Country.Names["es"]),
							"fa":    mmdbtype.String(info.Country.Names["fa"]),
							"fr":    mmdbtype.String(info.Country.Names["fr"]),
							"ja":    mmdbtype.String(info.Country.Names["ja"]),
							"ko":    mmdbtype.String(info.Country.Names["ko"]),
							"pt-BR": mmdbtype.String(info.Country.Names["pt-BR"]),
							"ru":    mmdbtype.String(info.Country.Names["ru"]),
							"zh-CN": mmdbtype.String(info.Country.Names["zh-CN"]),
						},
						"iso_code":             mmdbtype.String(entry.GetName()),
						"geoname_id":           mmdbtype.Uint32(info.Country.GeoNameID),
						"is_in_european_union": mmdbtype.Bool(info.Country.IsInEuropeanUnion),
					},
				}
			} else {
				record = mmdbtype.Map{
					"country": mmdbtype.Map{
						"names": mmdbtype.Map{
							"de":    mmdbtype.String(info.Country.Names["de"]),
							"en":    mmdbtype.String(info.Country.Names["en"]),
							"es":    mmdbtype.String(info.Country.Names["es"]),
							"fa":    mmdbtype.String(info.Country.Names["fa"]),
							"fr":    mmdbtype.String(info.Country.Names["fr"]),
							"ja":    mmdbtype.String(info.Country.Names["ja"]),
							"ko":    mmdbtype.String(info.Country.Names["ko"]),
							"pt-BR": mmdbtype.String(info.Country.Names["pt-BR"]),
							"ru":    mmdbtype.String(info.Country.Names["ru"]),
							"zh-CN": mmdbtype.String(info.Country.Names["zh-CN"]),
						},
						"iso_code":             mmdbtype.String(entry.GetName()),
						"geoname_id":           mmdbtype.Uint32(info.Country.GeoNameID),
						"is_in_european_union": mmdbtype.Bool(info.Country.IsInEuropeanUnion),
					},
				}
			}

		case TypeIPInfoCountryMMDBOut:
			// IPInfo 格式：从额外信息中获取完整记录
			info, found := extraInfo[entry.GetName()].(ipInfoLite)
			if !found {
				// 如果未找到额外信息，记录警告并使用简单记录
				log.Printf("⚠️ [type %s | action %s] not found extra info for list %s\n", g.Type, g.Action, entry.GetName())

				record = mmdbtype.Map{
					"country_code": mmdbtype.String(entry.GetName()),
				}
			} else {
				// 构建 IPInfo 格式的完整记录（包含大洲、国家等信息）
				record = mmdbtype.Map{
					"as_domain":      mmdbtype.String(info.ASDomain),
					"as_name":        mmdbtype.String(info.ASName),
					"asn":            mmdbtype.String(info.ASN),
					"continent":      mmdbtype.String(info.Continent),
					"continent_code": mmdbtype.String(info.ContinentCode),
					"country":        mmdbtype.String(info.Country),
					"country_code":   mmdbtype.String(entry.GetName()),
				}
			}

		default:
			return lib.ErrNotSupportedFormat
		}
	}

	// 遍历 CIDR 列表，将每个 CIDR 和对应的记录插入到 MMDB 写入器中
	for _, cidr := range entryCidr {
		// 解析 CIDR 字符串为网络地址
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			return err
		}
		// 将网络地址和记录插入到 MMDB 写入器中
		if err := writer.Insert(network, record); err != nil {
			return err
		}
	}

	return nil
}

// writeFile 将 MMDB 写入器内容写入文件
//
// 内部逻辑：
// 1. 创建输出目录（如果不存在）
// 2. 打开文件（如果存在则清空，如果不存在则创建）
// 3. 将 MMDB 写入器内容写入文件
// 4. 记录成功日志
func (g *GeoLite2CountryMMDBOut) writeFile(filename string, writer *mmdbwriter.Tree) error {
	// 创建输出目录（如果不存在），权限为 0755
	if err := os.MkdirAll(g.OutputDir, 0755); err != nil {
		return err
	}

	// 打开文件（如果存在则清空，如果不存在则创建），权限为 0644
	f, err := os.OpenFile(filepath.Join(g.OutputDir, filename), os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0644)
	if err != nil {
		return err
	}

	// 将 MMDB 写入器内容写入文件
	_, err = writer.WriteTo(f)
	if err != nil {
		return err
	}

	// 记录成功日志
	log.Printf("✅ [%s] %s --> %s", g.Type, filename, g.OutputDir)

	return nil
}
