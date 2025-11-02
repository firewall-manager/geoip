// stdout.go 标准输出插件
// 将容器中的数据转换为纯文本 CIDR 格式并输出到标准输出
package special

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// TypeStdout 插件类型标识符
	TypeStdout = "stdout"
	// DescStdout 插件描述
	DescStdout = "Convert data to plaintext CIDR format and output to standard output"
)

func init() {
	// 注册输出转换器配置创建器
	lib.RegisterOutputConfigCreator(TypeStdout, func(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
		return newStdout(action, data)
	})
	// 注册输出转换器
	lib.RegisterOutputConverter(TypeStdout, &Stdout{
		Description: DescStdout,
	})
}

// newStdout 创建标准输出转换器
// action: 操作类型（通常为 output）
// data: JSON 配置数据，包含 wantedList（可选）、excludedList（可选）和 onlyIPType（可选）
func newStdout(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
	var tmp struct {
		Want       []string   `json:"wantedList"`   // 要输出的列表名称（可选，为空则输出所有列表）
		Exclude    []string   `json:"excludedList"` // 要排除的列表名称（可选）
		OnlyIPType lib.IPType `json:"onlyIPType"`   // 仅输出的 IP 类型（可选，为空则输出所有类型）
	}

	// 如果有配置数据，解析 JSON
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tmp); err != nil {
			return nil, err
		}
	}

	return &Stdout{
		Type:        TypeStdout,
		Action:      action,
		Description: DescStdout,
		Want:        tmp.Want,
		Exclude:     tmp.Exclude,
		OnlyIPType:  tmp.OnlyIPType,
	}, nil
}

// Stdout 标准输出转换器结构
type Stdout struct {
	Type        string       // 转换器类型
	Action      lib.Action   // 操作类型
	Description string       // 描述信息
	Want        []string     // 要输出的列表名称（为空则输出所有）
	Exclude     []string     // 要排除的列表名称
	OnlyIPType  lib.IPType   // 仅输出的 IP 类型（为空则输出所有类型）
}

func (s *Stdout) GetType() string {
	return s.Type
}

func (s *Stdout) GetAction() lib.Action {
	return s.Action
}

func (s *Stdout) GetDescription() string {
	return s.Description
}

// Output 将容器中的数据输出到标准输出
//
// 内部逻辑：
// 1. 调用 filterAndSortList 获取要输出的列表名称（已过滤和排序）
// 2. 遍历每个列表名称：
//    - 从容器中获取对应的条目
//    - 如果条目不存在，跳过
//    - 调用 generateCIDRList 生成 CIDR 列表
//    - 如果生成失败，跳过该条目
//    - 将每个 CIDR 写入标准输出（每行一个）
func (s *Stdout) Output(container lib.Container) error {
	// 获取要输出的列表名称（已过滤和排序）
	for _, name := range s.filterAndSortList(container) {
		// 从容器中获取条目
		entry, found := container.GetEntry(name)
		if !found {
			continue
		}

		// 生成 CIDR 列表（根据 OnlyIPType 过滤）
		cidrList, err := s.generateCIDRList(entry)
		if err != nil {
			// 如果生成失败（如条目为空），跳过该条目
			continue
		}

		// 将每个 CIDR 写入标准输出，每行一个
		for _, cidr := range cidrList {
			io.WriteString(os.Stdout, cidr+"\n")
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
func (s *Stdout) filterAndSortList(container lib.Container) []string {
	// 构建排除映射表，用于快速判断列表是否应被排除
	excludeMap := make(map[string]bool)
	for _, exclude := range s.Exclude {
		// 转换为大写并去除空格
		if exclude = strings.ToUpper(strings.TrimSpace(exclude)); exclude != "" {
			excludeMap[exclude] = true
		}
	}

	// 如果指定了想要的列表，使用该列表
	wantList := make([]string, 0, len(s.Want))
	for _, want := range s.Want {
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

// generateCIDRList 从条目生成 CIDR 列表
//
// 内部逻辑：
// 1. 根据 OnlyIPType 配置确定要生成的 IP 类型
// 2. 调用条目的 MarshalText 方法序列化为文本格式
//    - 如果 OnlyIPType 为 IPv4，忽略 IPv6
//    - 如果 OnlyIPType 为 IPv6，忽略 IPv4
//    - 如果 OnlyIPType 为空，包含所有类型
// 3. 如果序列化失败或结果为空，返回错误
// 4. 返回 CIDR 字符串列表
func (s *Stdout) generateCIDRList(entry *lib.Entry) ([]string, error) {
	var entryList []string
	var err error
	switch s.OnlyIPType {
	case lib.IPv4:
		// 仅生成 IPv4 CIDR，忽略 IPv6
		entryList, err = entry.MarshalText(lib.IgnoreIPv6)
	case lib.IPv6:
		// 仅生成 IPv6 CIDR，忽略 IPv4
		entryList, err = entry.MarshalText(lib.IgnoreIPv4)
	default:
		// 生成所有类型的 CIDR
		entryList, err = entry.MarshalText()
	}
	if err != nil {
		return nil, err
	}

	// 如果生成的列表为空，返回错误
	if len(entryList) == 0 {
		return nil, errors.New("empty CIDR list")
	}

	return entryList, nil
}
