// dat_in.go V2Ray GeoIP dat 输入插件
// 从 V2Ray GeoIP dat 文件中读取 IP/CIDR 数据
package v2ray

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
	"google.golang.org/protobuf/proto"
)

const (
	// TypeGeoIPDatIn 插件类型标识符
	TypeGeoIPDatIn = "v2rayGeoIPDat"
	// DescGeoIPDatIn 插件描述
	DescGeoIPDatIn = "Convert V2Ray GeoIP dat to other formats"
)

func init() {
	// 注册 V2Ray GeoIP dat 输入转换器配置创建器
	lib.RegisterInputConfigCreator(TypeGeoIPDatIn, func(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
		return newGeoIPDatIn(action, data)
	})
	// 注册 V2Ray GeoIP dat 输入转换器
	lib.RegisterInputConverter(TypeGeoIPDatIn, &GeoIPDatIn{
		Description: DescGeoIPDatIn,
	})
}

// newGeoIPDatIn 创建 V2Ray GeoIP dat 输入转换器
// action: 操作类型（add 或 remove）
// data: JSON 配置数据，包含：
//   - uri: dat 文件 URI（必需，本地路径或远程 URL）
//   - wantedList: 要处理的国家代码列表（可选）
//   - onlyIPType: 仅处理的 IP 类型（可选）
//
// 内部逻辑：
// 1. 解析 JSON 配置数据
// 2. 验证 URI 是否提供（必需参数）
// 3. 过滤和构建想要的列表映射表（用于过滤国家代码）
// 4. 创建并返回转换器实例
func newGeoIPDatIn(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
	var tmp struct {
		URI        string     `json:"uri"`        // dat 文件 URI（本地路径或远程 URL）
		Want       []string   `json:"wantedList"` // 要处理的国家代码列表
		OnlyIPType lib.IPType `json:"onlyIPType"` // 仅处理的 IP 类型
	}

	// 解析 JSON 配置数据
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tmp); err != nil {
			return nil, err
		}
	}

	// 验证 URI 是否提供（必需参数）
	if tmp.URI == "" {
		return nil, fmt.Errorf("❌ [type %s | action %s] uri must be specified in config", TypeGeoIPDatIn, action)
	}

	// 过滤和构建想要的列表映射表
	wantList := make(map[string]bool)
	for _, want := range tmp.Want {
		// 转换为大写并去除空格
		if want = strings.ToUpper(strings.TrimSpace(want)); want != "" {
			wantList[want] = true
		}
	}

	return &GeoIPDatIn{
		Type:        TypeGeoIPDatIn,
		Action:      action,
		Description: DescGeoIPDatIn,
		URI:         tmp.URI,
		Want:        wantList,
		OnlyIPType:  tmp.OnlyIPType,
	}, nil
}

// GeoIPDatIn V2Ray GeoIP dat 输入转换器结构
type GeoIPDatIn struct {
	Type        string           // 转换器类型
	Action      lib.Action       // 操作类型
	Description string           // 描述信息
	URI         string           // dat 文件 URI（本地路径或远程 URL）
	Want        map[string]bool  // 要处理的国家代码映射表（用于过滤）
	OnlyIPType  lib.IPType       // 仅处理的 IP 类型
}

func (g *GeoIPDatIn) GetType() string {
	return g.Type
}

func (g *GeoIPDatIn) GetAction() lib.Action {
	return g.Action
}

func (g *GeoIPDatIn) GetDescription() string {
	return g.Description
}

// Input 从 V2Ray GeoIP dat 文件中读取 IP/CIDR 并添加到容器中
//
// 内部逻辑：
// 1. 根据 URI 类型选择相应的读取方式：
//    - 如果是 HTTP/HTTPS URL，从远程获取
//    - 否则从本地文件读取
// 2. 调用 generateEntries 从 dat 文件内容生成条目（按国家代码组织）
// 3. 验证是否至少生成了一个条目
// 4. 根据 OnlyIPType 配置确定要忽略的 IP 类型
// 5. 根据操作类型将条目添加到容器或从容器中移除：
//    - ActionAdd: 添加到容器
//    - ActionRemove: 从容器中移除前缀
func (g *GeoIPDatIn) Input(container lib.Container) (lib.Container, error) {
	entries := make(map[string]*lib.Entry)
	var err error

	// 根据 URI 类型选择相应的读取方式
	switch {
	case strings.HasPrefix(strings.ToLower(g.URI), "http://"), strings.HasPrefix(strings.ToLower(g.URI), "https://"):
		// 远程 URL，从远程获取
		err = g.walkRemoteFile(g.URI, entries)
	default:
		// 本地路径，从本地文件读取
		err = g.walkLocalFile(g.URI, entries)
	}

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

// walkLocalFile 处理本地 dat 文件并读取 IP/CIDR
//
// 内部逻辑：
// 1. 打开本地文件
// 2. 调用 generateEntries 解析文件内容并生成条目
func (g *GeoIPDatIn) walkLocalFile(path string, entries map[string]*lib.Entry) error {
	// 打开本地文件
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// 解析文件内容并生成条目
	if err := g.generateEntries(file, entries); err != nil {
		return err
	}

	return nil
}

// walkRemoteFile 处理远程 dat 文件并读取 IP/CIDR
//
// 内部逻辑：
// 1. 使用 http.Get 从远程 URL 获取文件内容
// 2. 检查 HTTP 状态码是否为 200（成功）
// 3. 调用 generateEntries 解析响应体内容并生成条目
func (g *GeoIPDatIn) walkRemoteFile(url string, entries map[string]*lib.Entry) error {
	// 从远程 URL 获取文件
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 检查 HTTP 状态码
	if resp.StatusCode != 200 {
		return fmt.Errorf("❌ [type %s | action %s] failed to get remote file %s, http status code %d", g.Type, g.Action, url, resp.StatusCode)
	}

	// 解析响应体内容并生成条目
	if err := g.generateEntries(resp.Body, entries); err != nil {
		return err
	}

	return nil
}

// generateEntries 从 dat 文件内容生成条目
//
// 内部逻辑：
// 1. 读取所有字节数据
// 2. 使用 Protocol Buffers 反序列化数据为 GeoIPList 结构
// 3. 遍历每个 GeoIP 条目：
//    - 提取国家代码并转换为大写
//    - 如果指定了想要的列表（Want），检查该国家是否在列表中，如果不在则跳过
//    - 获取或创建对应国家代码的条目
//    - 遍历该国家的所有 CIDR，将每个 CIDR 转换为 "IP/前缀" 格式并添加到条目中
// 4. 返回生成的条目映射表
func (g *GeoIPDatIn) generateEntries(reader io.Reader, entries map[string]*lib.Entry) error {
	// 读取所有字节数据
	geoipBytes, err := io.ReadAll(reader)
	if err != nil {
		return err
	}

	// 使用 Protocol Buffers 反序列化数据
	var geoipList GeoIPList
	if err := proto.Unmarshal(geoipBytes, &geoipList); err != nil {
		return err
	}

	// 遍历每个 GeoIP 条目
	for _, geoip := range geoipList.Entry {
		// 提取国家代码并转换为大写
		name := strings.ToUpper(strings.TrimSpace(geoip.CountryCode))

		// 如果指定了想要的列表，检查当前国家是否在列表中
		if len(g.Want) > 0 && !g.Want[name] {
			continue
		}

		// 获取或创建对应国家代码的条目
		entry, found := entries[name]
		if !found {
			entry = lib.NewEntry(name)
		}

		// 遍历该国家的所有 CIDR
		for _, v2rayCIDR := range geoip.Cidr {
			// 将 V2Ray CIDR 格式（IP 字节数组 + 前缀长度）转换为 "IP/前缀" 格式
			ipStr := net.IP(v2rayCIDR.GetIp()).String() + "/" + fmt.Sprint(v2rayCIDR.GetPrefix())
			// 添加到条目中
			if err := entry.AddPrefix(ipStr); err != nil {
				return err
			}
		}

		entries[name] = entry
	}

	return nil
}
