// maxmind_country_mmdb_in.go MaxMind GeoLite2 Country MMDB 输入插件
// 从 MaxMind GeoLite2 Country MMDB 数据库中读取 IP/CIDR 数据
package maxmind

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
	"github.com/oschwald/geoip2-golang"
	"github.com/oschwald/maxminddb-golang"
)

const (
	// TypeGeoLite2CountryMMDBIn 插件类型标识符
	TypeGeoLite2CountryMMDBIn = "maxmindMMDB"
	// DescGeoLite2CountryMMDBIn 插件描述
	DescGeoLite2CountryMMDBIn = "Convert MaxMind mmdb database to other formats"
)

func init() {
	// 注册 MaxMind MMDB 输入转换器配置创建器
	lib.RegisterInputConfigCreator(TypeGeoLite2CountryMMDBIn, func(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
		return newGeoLite2CountryMMDBIn(TypeGeoLite2CountryMMDBIn, DescGeoLite2CountryMMDBIn, action, data)
	})
	// 注册 MaxMind MMDB 输入转换器
	lib.RegisterInputConverter(TypeGeoLite2CountryMMDBIn, &GeoLite2CountryMMDBIn{
		Description: DescGeoLite2CountryMMDBIn,
	})
}

// GeoLite2CountryMMDBIn MaxMind MMDB 输入转换器结构
type GeoLite2CountryMMDBIn struct {
	Type        string           // 转换器类型
	Action      lib.Action       // 操作类型
	Description string           // 描述信息
	URI         string           // MMDB 文件 URI（本地路径或远程 URL）
	Want        map[string]bool  // 要处理的国家代码映射表（用于过滤）
	OnlyIPType  lib.IPType       // 仅处理的 IP 类型
}

func (g *GeoLite2CountryMMDBIn) GetType() string {
	return g.Type
}

func (g *GeoLite2CountryMMDBIn) GetAction() lib.Action {
	return g.Action
}

func (g *GeoLite2CountryMMDBIn) GetDescription() string {
	return g.Description
}

// Input 从 MMDB 文件中读取 IP/CIDR 并添加到容器中
//
// 内部逻辑：
// 1. 根据 URI 类型获取 MMDB 文件内容：
//    - 如果是 HTTP/HTTPS URL，从远程获取
//    - 否则从本地文件读取
// 2. 调用 generateEntries 从 MMDB 内容生成条目
// 3. 验证是否至少生成了一个条目
// 4. 根据 OnlyIPType 配置确定要忽略的 IP 类型
// 5. 根据操作类型将条目添加到容器或从容器中移除：
//    - ActionAdd: 添加到容器
//    - ActionRemove: 从容器中移除前缀
func (g *GeoLite2CountryMMDBIn) Input(container lib.Container) (lib.Container, error) {
	var content []byte
	var err error
	// 根据 URI 类型获取文件内容
	switch {
	case strings.HasPrefix(strings.ToLower(g.URI), "http://"), strings.HasPrefix(strings.ToLower(g.URI), "https://"):
		// 远程 URL，从远程获取
		content, err = lib.GetRemoteURLContent(g.URI)
	default:
		// 本地路径，从本地文件读取
		content, err = os.ReadFile(g.URI)
	}
	if err != nil {
		return nil, err
	}

	// 从 MMDB 内容生成条目（按国家代码组织）
	entries := make(map[string]*lib.Entry, 300)
	err = g.generateEntries(content, entries)
	if err != nil {
		return nil, err
	}

	// 验证是否至少生成了一个条目
	if len(entries) == 0 {
		return nil, fmt.Errorf("❌ [type %s | action %s] no entry is generated", g.Type, g.Action)
	}

	// 根据 OnlyIPType 配置确定要忽略的 IP 类型
	var ignoreIPType lib.IgnoreIPOption
	switch g.OnlyIPType {
	case lib.IPv4:
		// 如果只处理 IPv4，忽略 IPv6
		ignoreIPType = lib.IgnoreIPv6
	case lib.IPv6:
		// 如果只处理 IPv6，忽略 IPv4
		ignoreIPType = lib.IgnoreIPv4
	}

	// 遍历所有生成的条目，根据操作类型执行相应操作
	for _, entry := range entries {
		switch g.Action {
		case lib.ActionAdd:
			// 添加操作：将条目添加到容器
			if err := container.Add(entry, ignoreIPType); err != nil {
				return nil, err
			}
		case lib.ActionRemove:
			// 删除操作：从容器中移除条目的前缀
			if err := container.Remove(entry, lib.CaseRemovePrefix, ignoreIPType); err != nil {
				return nil, err
			}
		default:
			return nil, lib.ErrUnknownAction
		}
	}

	return container, nil
}

// generateEntries 从 MMDB 文件内容生成条目
//
// 内部逻辑：
// 1. 使用 maxminddb.FromBytes 从字节数组创建数据库
// 2. 获取所有网络（跳过别名网络）
// 3. 遍历每个网络：
//    - 根据转换器类型解析记录（GeoLite2/DB-IP 使用 geoip2.Country，IPInfo 使用 ipInfoLite）
//    - 提取国家代码：
//      * GeoLite2/DB-IP: 优先使用 Country.IsoCode，其次 RegisteredCountry.IsoCode，最后 RepresentedCountry.IsoCode
//      * IPInfo: 使用 CountryCode 字段
//    - 如果国家代码为空或子网为空，跳过
//    - 如果指定了想要的列表（Want），检查该国家是否在列表中，如果不在则跳过
//    - 获取或创建对应国家代码的条目
//    - 将子网添加到条目中
// 4. 检查网络遍历是否有错误
func (g *GeoLite2CountryMMDBIn) generateEntries(content []byte, entries map[string]*lib.Entry) error {
	// 从字节数组创建 MMDB 数据库
	db, err := maxminddb.FromBytes(content)
	if err != nil {
		return err
	}
	defer db.Close()

	// 获取所有网络（跳过别名网络）
	networks := db.Networks(maxminddb.SkipAliasedNetworks)
	// 遍历每个网络
	for networks.Next() {
		var name string
		var subnet *net.IPNet
		var err error

		// 根据转换器类型解析记录
		switch g.Type {
		case TypeGeoLite2CountryMMDBIn, TypeDBIPCountryMMDBIn:
			// GeoLite2 或 DB-IP 格式
			var record geoip2.Country
			subnet, err = networks.Network(&record)
			if err != nil {
				return err
			}

			// 提取国家代码（优先级：Country > RegisteredCountry > RepresentedCountry）
			switch {
			case strings.TrimSpace(record.Country.IsoCode) != "":
				name = strings.ToUpper(strings.TrimSpace(record.Country.IsoCode))
			case strings.TrimSpace(record.RegisteredCountry.IsoCode) != "":
				name = strings.ToUpper(strings.TrimSpace(record.RegisteredCountry.IsoCode))
			case strings.TrimSpace(record.RepresentedCountry.IsoCode) != "":
				name = strings.ToUpper(strings.TrimSpace(record.RepresentedCountry.IsoCode))
			}

		case TypeIPInfoCountryMMDBIn:
			// IPInfo 格式
			var record ipInfoLite
			subnet, err = networks.Network(&record)
			if err != nil {
				return err
			}
			name = strings.ToUpper(strings.TrimSpace(record.CountryCode))

		default:
			return lib.ErrNotSupportedFormat
		}

		// 如果国家代码为空或子网为空，跳过
		if name == "" || subnet == nil {
			continue
		}

		// 如果指定了想要的列表，检查当前国家是否在列表中
		if len(g.Want) > 0 && !g.Want[name] {
			continue
		}

		// 获取或创建对应国家代码的条目
		entry, found := entries[name]
		if !found {
			entry = lib.NewEntry(name)
		}

		// 将子网添加到条目中
		if err := entry.AddPrefix(subnet); err != nil {
			return err
		}

		entries[name] = entry
	}

	// 检查网络遍历是否有错误
	if networks.Err() != nil {
		return networks.Err()
	}

	return nil
}
