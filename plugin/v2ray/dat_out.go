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

func (g *GeoIPDatOut) Output(container lib.Container) error {
	geoIPList := new(GeoIPList)
	geoIPList.Entry = make([]*GeoIP, 0, 300)
	updated := false

	for _, name := range g.filterAndSortList(container) {
		entry, found := container.GetEntry(name)
		if !found {
			log.Printf("❌ entry %s not found\n", name)
			continue
		}

		geoIP, err := g.generateGeoIP(entry)
		if err != nil {
			return err
		}
		geoIPList.Entry = append(geoIPList.Entry, geoIP)
		updated = true

		if g.OneFilePerList {
			geoIPBytes, err := proto.Marshal(geoIPList)
			if err != nil {
				return err
			}

			filename := strings.ToLower(entry.GetName()) + ".dat"
			if err := g.writeFile(filename, geoIPBytes); err != nil {
				return err
			}

			geoIPList.Entry = nil
		}
	}

	if !g.OneFilePerList && updated {
		// Sort to make reproducible builds
		g.sort(geoIPList)

		geoIPBytes, err := proto.Marshal(geoIPList)
		if err != nil {
			return err
		}
		if err := g.writeFile(g.OutputName, geoIPBytes); err != nil {
			return err
		}
	}

	return nil
}

func (g *GeoIPDatOut) filterAndSortList(container lib.Container) []string {
	excludeMap := make(map[string]bool)
	for _, exclude := range g.Exclude {
		if exclude = strings.ToUpper(strings.TrimSpace(exclude)); exclude != "" {
			excludeMap[exclude] = true
		}
	}

	wantList := make([]string, 0, len(g.Want))
	for _, want := range g.Want {
		if want = strings.ToUpper(strings.TrimSpace(want)); want != "" && !excludeMap[want] {
			wantList = append(wantList, want)
		}
	}

	if len(wantList) > 0 {
		// Sort the list
		slices.Sort(wantList)
		return wantList
	}

	list := make([]string, 0, 300)
	for entry := range container.Loop() {
		name := entry.GetName()
		if excludeMap[name] {
			continue
		}
		list = append(list, name)
	}

	// Sort the list
	slices.Sort(list)

	return list
}

func (g *GeoIPDatOut) generateGeoIP(entry *lib.Entry) (*GeoIP, error) {
	var entryCidr []netip.Prefix
	var err error
	switch g.OnlyIPType {
	case lib.IPv4:
		entryCidr, err = entry.MarshalPrefix(lib.IgnoreIPv6)
	case lib.IPv6:
		entryCidr, err = entry.MarshalPrefix(lib.IgnoreIPv4)
	default:
		entryCidr, err = entry.MarshalPrefix()
	}
	if err != nil {
		return nil, err
	}

	v2rayCIDR := make([]*CIDR, 0, len(entryCidr))
	for _, prefix := range entryCidr {
		v2rayCIDR = append(v2rayCIDR, &CIDR{
			Ip:     prefix.Addr().AsSlice(),
			Prefix: uint32(prefix.Bits()),
		})
	}

	if len(v2rayCIDR) > 0 {
		return &GeoIP{
			CountryCode: entry.GetName(),
			Cidr:        v2rayCIDR,
		}, nil
	}

	return nil, fmt.Errorf("❌ [type %s | action %s] entry %s has no CIDR", g.Type, g.Action, entry.GetName())
}

// Sort by country code to make reproducible builds
func (g *GeoIPDatOut) sort(list *GeoIPList) {
	sort.SliceStable(list.Entry, func(i, j int) bool {
		return list.Entry[i].CountryCode < list.Entry[j].CountryCode
	})
}

func (g *GeoIPDatOut) writeFile(filename string, geoIPBytes []byte) error {
	if err := os.MkdirAll(g.OutputDir, 0755); err != nil {
		return err
	}

	if err := os.WriteFile(filepath.Join(g.OutputDir, filename), geoIPBytes, 0644); err != nil {
		return err
	}

	log.Printf("✅ [%s] %s --> %s", g.Type, filename, g.OutputDir)

	return nil
}
