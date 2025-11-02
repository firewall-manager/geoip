// dat_out.go V2Ray GeoIP dat 输出插件
// 将容器中的数据转换为 V2Ray GeoIP dat 格式并输出到文件
package v2ray

import (
	"encoding/json"
	"fmt"
	"log"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
	"google.golang.org/protobuf/proto"
)

const (
	// TypeGeoIPDatOut 插件类型标识符
	TypeGeoIPDatOut = "v2rayGeoIPDat"
	// DescGeoIPDatOut 插件描述
	DescGeoIPDatOut = "Convert data to V2Ray GeoIP dat format"
)

var (
	// 默认输出文件名和目录路径
	defaultOutputName = "geoip.dat"                        // 默认输出文件名
	defaultOutputDir  = filepath.Join("./", "output", "dat") // 默认输出目录
)

func init() {
	// 注册 V2Ray GeoIP dat 输出转换器配置创建器
	lib.RegisterOutputConfigCreator(TypeGeoIPDatOut, func(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
		return newGeoIPDatOut(action, data)
	})
	// 注册 V2Ray GeoIP dat 输出转换器
	lib.RegisterOutputConverter(TypeGeoIPDatOut, &GeoIPDatOut{
		Description: DescGeoIPDatOut,
	})
}

// newGeoIPDatOut 创建 V2Ray GeoIP dat 输出转换器
// action: 操作类型（通常为 output）
// data: JSON 配置数据，包含：
//   - outputName: 输出文件名（可选，默认为 "geoip.dat"）
//   - outputDir: 输出目录（可选，为空则使用默认目录）
//   - wantedList: 要输出的列表名称（可选）
//   - excludedList: 要排除的列表名称（可选）
//   - oneFilePerList: 是否为每个列表生成一个文件（可选，默认为 false）
//   - onlyIPType: 仅输出的 IP 类型（可选）
//
// 内部逻辑：
// 1. 解析 JSON 配置数据
// 2. 如果未指定输出文件名，默认为 "geoip.dat"
// 3. 如果未指定输出目录，使用默认目录
// 4. 创建并返回转换器实例
func newGeoIPDatOut(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
	var tmp struct {
		OutputName     string     `json:"outputName"`     // 输出文件名
		OutputDir      string     `json:"outputDir"`      // 输出目录
		Want           []string   `json:"wantedList"`     // 要输出的列表名称
		Exclude        []string   `json:"excludedList"`   // 要排除的列表名称
		OneFilePerList bool       `json:"oneFilePerList"` // 是否为每个列表生成一个文件
		OnlyIPType     lib.IPType `json:"onlyIPType"`     // 仅输出的 IP 类型
	}

	// 解析 JSON 配置数据
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tmp); err != nil {
			return nil, err
		}
	}

	// 如果未指定输出文件名，使用默认值
	if tmp.OutputName == "" {
		tmp.OutputName = defaultOutputName
	}

	// 如果未指定输出目录，使用默认目录
	if tmp.OutputDir == "" {
		tmp.OutputDir = defaultOutputDir
	}

	return &GeoIPDatOut{
		Type:           TypeGeoIPDatOut,
		Action:         action,
		Description:    DescGeoIPDatOut,
		OutputName:     tmp.OutputName,
		OutputDir:      tmp.OutputDir,
		Want:           tmp.Want,
		Exclude:        tmp.Exclude,
		OneFilePerList: tmp.OneFilePerList,
		OnlyIPType:     tmp.OnlyIPType,
	}, nil
}

// GeoIPDatOut V2Ray GeoIP dat 输出转换器结构
type GeoIPDatOut struct {
	Type           string       // 转换器类型
	Action         lib.Action   // 操作类型
	Description    string       // 描述信息
	OutputName     string       // 输出文件名
	OutputDir      string       // 输出目录
	Want           []string     // 要输出的列表名称
	Exclude        []string     // 要排除的列表名称
	OneFilePerList bool         // 是否为每个列表生成一个文件
	OnlyIPType     lib.IPType   // 仅输出的 IP 类型
}

func (g *GeoIPDatOut) GetType() string {
	return g.Type
}

func (g *GeoIPDatOut) GetAction() lib.Action {
	return g.Action
}

func (g *GeoIPDatOut) GetDescription() string {
	return g.Description
}

// Output 将容器中的数据输出为 V2Ray GeoIP dat 格式文件
//
// 内部逻辑：
// 1. 创建 GeoIPList 结构用于存储所有 GeoIP 条目
// 2. 调用 filterAndSortList 获取要输出的列表名称（已过滤和排序）
// 3. 遍历每个列表名称：
//    - 从容器中获取对应的条目
//    - 如果条目不存在，记录警告并跳过
//    - 调用 generateGeoIP 将条目转换为 GeoIP 结构
//    - 将 GeoIP 添加到 GeoIPList
//    - 如果启用了 OneFilePerList，立即将该列表序列化并写入文件（文件名：列表名小写 + ".dat"）
// 4. 如果未启用 OneFilePerList 且至少处理了一个条目：
//    - 对 GeoIPList 进行排序（按国家代码，确保可重现构建）
//    - 将整个 GeoIPList 序列化为 Protocol Buffers 格式
//    - 写入到指定的输出文件
func (g *GeoIPDatOut) Output(container lib.Container) error {
	// 创建 GeoIPList 结构
	geoIPList := new(GeoIPList)
	geoIPList.Entry = make([]*GeoIP, 0, 300)
	updated := false

	// 获取要输出的列表名称（已过滤和排序）
	for _, name := range g.filterAndSortList(container) {
		// 从容器中获取条目
		entry, found := container.GetEntry(name)
		if !found {
			// 如果条目不存在，记录警告并跳过
			log.Printf("❌ entry %s not found\n", name)
			continue
		}

		// 将条目转换为 GeoIP 结构
		geoIP, err := g.generateGeoIP(entry)
		if err != nil {
			return err
		}
		geoIPList.Entry = append(geoIPList.Entry, geoIP)
		updated = true

		// 如果启用了 OneFilePerList，立即写入文件
		if g.OneFilePerList {
			// 序列化为 Protocol Buffers 格式
			geoIPBytes, err := proto.Marshal(geoIPList)
			if err != nil {
				return err
			}

			// 生成文件名（列表名小写 + ".dat"）
			filename := strings.ToLower(entry.GetName()) + ".dat"
			// 写入文件
			if err := g.writeFile(filename, geoIPBytes); err != nil {
				return err
			}

			// 清空列表，准备下一个列表
			geoIPList.Entry = nil
		}
	}

	// 如果未启用 OneFilePerList 且至少处理了一个条目，写入单个文件
	if !g.OneFilePerList && updated {
		// 按国家代码排序，确保可重现构建
		g.sort(geoIPList)

		// 序列化为 Protocol Buffers 格式
		geoIPBytes, err := proto.Marshal(geoIPList)
		if err != nil {
			return err
		}
		// 写入到指定的输出文件
		if err := g.writeFile(g.OutputName, geoIPBytes); err != nil {
			return err
		}
	}

	return nil
}

// filterAndSortList 过滤和排序要输出的列表名称
//
// 内部逻辑：
// 1. 构建排除映射表：将排除列表转换为 map 以便快速查找
// 2. 如果指定了想要的列表（Want）：
//    - 遍历想要的列表，去除排除的列表
//    - 对结果进行排序并返回
// 3. 如果没有指定想要的列表：
//    - 遍历容器中的所有条目
//    - 去除排除的列表
//    - 对结果进行排序并返回
func (g *GeoIPDatOut) filterAndSortList(container lib.Container) []string {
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

	// 如果想要的列表不为空，排序后返回
	if len(wantList) > 0 {
		// 对列表进行排序
		slices.Sort(wantList)
		return wantList
	}

	// 如果没有指定想要的列表，使用容器中的所有条目
	list := make([]string, 0, 300)
	for entry := range container.Loop() {
		name := entry.GetName()
		// 跳过排除列表中的条目
		if excludeMap[name] {
			continue
		}
		list = append(list, name)
	}

	// 对列表进行排序
	slices.Sort(list)

	return list
}

// generateGeoIP 将条目转换为 V2Ray GeoIP 结构
//
// 内部逻辑：
// 1. 根据 OnlyIPType 配置从条目中提取 CIDR 前缀列表
//    - 如果 OnlyIPType 为 IPv4，忽略 IPv6
//    - 如果 OnlyIPType 为 IPv6，忽略 IPv4
//    - 如果 OnlyIPType 为空，包含所有类型
// 2. 将每个 netip.Prefix 转换为 V2Ray CIDR 格式（IP 字节数组 + 前缀长度）
// 3. 创建 GeoIP 结构并返回
// 4. 如果条目没有 CIDR，返回错误
func (g *GeoIPDatOut) generateGeoIP(entry *lib.Entry) (*GeoIP, error) {
	// 根据 OnlyIPType 配置从条目中提取 CIDR 前缀列表
	var entryCidr []netip.Prefix
	var err error
	switch g.OnlyIPType {
	case lib.IPv4:
		// 仅提取 IPv4 前缀
		entryCidr, err = entry.MarshalPrefix(lib.IgnoreIPv6)
	case lib.IPv6:
		// 仅提取 IPv6 前缀
		entryCidr, err = entry.MarshalPrefix(lib.IgnoreIPv4)
	default:
		// 提取所有类型的前缀
		entryCidr, err = entry.MarshalPrefix()
	}
	if err != nil {
		return nil, err
	}

	// 将每个前缀转换为 V2Ray CIDR 格式
	v2rayCIDR := make([]*CIDR, 0, len(entryCidr))
	for _, prefix := range entryCidr {
		v2rayCIDR = append(v2rayCIDR, &CIDR{
			Ip:     prefix.Addr().AsSlice(),   // IP 地址的字节数组（4 字节 IPv4 或 16 字节 IPv6）
			Prefix: uint32(prefix.Bits()),     // 前缀长度（网络掩码中前导 1 的数量）
		})
	}

	// 如果条目没有 CIDR，返回错误
	if len(v2rayCIDR) > 0 {
		return &GeoIP{
			CountryCode: entry.GetName(), // 国家代码
			Cidr:        v2rayCIDR,       // CIDR 列表
		}, nil
	}

	return nil, fmt.Errorf("❌ [type %s | action %s] entry %s has no CIDR", g.Type, g.Action, entry.GetName())
}

// sort 按国家代码对 GeoIPList 进行排序
// 用于确保可重现构建（相同的输入产生相同的输出文件）
func (g *GeoIPDatOut) sort(list *GeoIPList) {
	sort.SliceStable(list.Entry, func(i, j int) bool {
		return list.Entry[i].CountryCode < list.Entry[j].CountryCode
	})
}

// writeFile 将序列化后的 GeoIP 数据写入文件
//
// 内部逻辑：
// 1. 创建输出目录（如果不存在）
// 2. 将数据写入文件
// 3. 记录成功日志
func (g *GeoIPDatOut) writeFile(filename string, geoIPBytes []byte) error {
	// 创建输出目录（如果不存在），权限为 0755
	if err := os.MkdirAll(g.OutputDir, 0755); err != nil {
		return err
	}

	// 将数据写入文件，权限为 0644
	if err := os.WriteFile(filepath.Join(g.OutputDir, filename), geoIPBytes, 0644); err != nil {
		return err
	}

	// 记录成功日志
	log.Printf("✅ [%s] %s --> %s", g.Type, filename, g.OutputDir)

	return nil
}
