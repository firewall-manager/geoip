// srs_out.go sing-box SRS 输出插件
// 将容器中的数据转换为 sing-box SRS（规则集）格式并输出到文件
package singbox

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
	"github.com/sagernet/sing-box/common/srs"
	"github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/option"
)

const (
	// TypeSRSOut 插件类型标识符
	TypeSRSOut = "singboxSRS"
	// DescSRSOut 插件描述
	DescSRSOut = "Convert data to sing-box SRS format"
)

var (
	// 默认输出目录路径
	defaultOutputDir = filepath.Join("./", "output", "srs") // sing-box SRS 默认输出目录
)

func init() {
	// 注册 sing-box SRS 输出转换器配置创建器
	lib.RegisterOutputConfigCreator(TypeSRSOut, func(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
		return newSRSOut(action, data)
	})
	// 注册 sing-box SRS 输出转换器
	lib.RegisterOutputConverter(TypeSRSOut, &SRSOut{
		Description: DescSRSOut,
	})
}

// newSRSOut 创建 sing-box SRS 输出转换器
// action: 操作类型（通常为 output）
// data: JSON 配置数据，包含：
//   - outputDir: 输出目录（可选，为空则使用默认目录）
//   - wantedList: 要输出的列表名称（可选）
//   - excludedList: 要排除的列表名称（可选）
//   - onlyIPType: 仅输出的 IP 类型（可选）
//
// 内部逻辑：
// 1. 解析 JSON 配置数据
// 2. 如果未指定输出目录，使用默认目录
// 3. 创建并返回转换器实例
func newSRSOut(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
	var tmp struct {
		OutputDir  string     `json:"outputDir"`  // 输出目录
		Want       []string   `json:"wantedList"` // 要输出的列表名称
		Exclude    []string   `json:"excludedList"` // 要排除的列表名称
		OnlyIPType lib.IPType `json:"onlyIPType"` // 仅输出的 IP 类型
	}

	// 解析 JSON 配置数据
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tmp); err != nil {
			return nil, err
		}
	}

	// 如果未指定输出目录，使用默认目录
	if tmp.OutputDir == "" {
		tmp.OutputDir = defaultOutputDir
	}

	return &SRSOut{
		Type:        TypeSRSOut,
		Action:      action,
		Description: DescSRSOut,
		OutputDir:   tmp.OutputDir,
		Want:        tmp.Want,
		Exclude:     tmp.Exclude,
		OnlyIPType:  tmp.OnlyIPType,
	}, nil
}

// SRSOut sing-box SRS 输出转换器结构
type SRSOut struct {
	Type        string       // 转换器类型
	Action      lib.Action   // 操作类型
	Description string       // 描述信息
	OutputDir   string       // 输出目录
	Want        []string     // 要输出的列表名称
	Exclude     []string     // 要排除的列表名称
	OnlyIPType  lib.IPType   // 仅输出的 IP 类型
}

func (s *SRSOut) GetType() string {
	return s.Type
}

func (s *SRSOut) GetAction() lib.Action {
	return s.Action
}

func (s *SRSOut) GetDescription() string {
	return s.Description
}

// Output 将容器中的数据输出为 sing-box SRS 格式文件
//
// 内部逻辑：
// 1. 调用 filterAndSortList 获取要输出的列表名称（已过滤和排序）
// 2. 遍历每个列表名称：
//    - 从容器中获取对应的条目
//    - 如果条目不存在，记录警告并跳过
//    - 调用 generate 生成 SRS 格式文件并写入
func (s *SRSOut) Output(container lib.Container) error {
	// 获取要输出的列表名称（已过滤和排序）
	for _, name := range s.filterAndSortList(container) {
		// 从容器中获取条目
		entry, found := container.GetEntry(name)
		if !found {
			// 如果条目不存在，记录警告并跳过
			log.Printf("❌ entry %s not found\n", name)
			continue
		}

		// 生成 SRS 格式文件并写入
		if err := s.generate(entry); err != nil {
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
func (s *SRSOut) filterAndSortList(container lib.Container) []string {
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

// generate 为条目生成 SRS 格式文件并写入
//
// 内部逻辑：
// 1. 调用 marshalRuleSet 将条目序列化为 PlainRuleSet 结构
// 2. 生成文件名（条目名称小写 + ".srs"）
// 3. 调用 writeFile 将规则集写入文件
func (s *SRSOut) generate(entry *lib.Entry) error {
	// 将条目序列化为 PlainRuleSet 结构
	ruleset, err := s.marshalRuleSet(entry)
	if err != nil {
		return err
	}

	// 生成文件名（条目名称转换为小写 + ".srs"）
	filename := strings.ToLower(entry.GetName()) + ".srs"
	// 将规则集写入文件
	if err := s.writeFile(filename, ruleset); err != nil {
		return err
	}

	return nil
}

// marshalRuleSet 将条目序列化为 sing-box PlainRuleSet 结构
//
// 内部逻辑：
// 1. 根据 OnlyIPType 配置从条目中提取 CIDR 列表
//    - 如果 OnlyIPType 为 IPv4，忽略 IPv6
//    - 如果 OnlyIPType 为 IPv6，忽略 IPv4
//    - 如果 OnlyIPType 为空，包含所有类型
// 2. 创建 DefaultHeadlessRule，将 CIDR 列表设置为 IPCIDR 字段
// 3. 创建 PlainRuleSet，包含一个类型为 RuleTypeDefault 的规则
// 4. 如果条目没有 CIDR，返回错误
func (s *SRSOut) marshalRuleSet(entry *lib.Entry) (*option.PlainRuleSet, error) {
	// 根据 OnlyIPType 配置从条目中提取 CIDR 列表
	var entryCidr []string
	var err error
	switch s.OnlyIPType {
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
		return nil, err
	}

	// 创建 DefaultHeadlessRule，设置 IPCIDR 字段
	var headlessRule option.DefaultHeadlessRule
	headlessRule.IPCIDR = entryCidr

	// 创建 PlainRuleSet，包含一个类型为 RuleTypeDefault 的规则
	var plainRuleSet option.PlainRuleSet
	plainRuleSet.Rules = []option.HeadlessRule{
		{
			Type:           constant.RuleTypeDefault, // 规则类型：默认规则
			DefaultOptions: headlessRule,            // 默认规则选项（包含 IPCIDR 列表）
		},
	}

	// 如果条目没有 CIDR，返回错误
	if len(headlessRule.IPCIDR) > 0 {
		return &plainRuleSet, nil
	}

	return nil, fmt.Errorf("❌ [type %s | action %s] entry %s has no CIDR", s.Type, s.Action, entry.GetName())
}

// writeFile 将规则集写入 SRS 格式文件
//
// 内部逻辑：
// 1. 创建输出目录（如果不存在）
// 2. 创建文件
// 3. 使用 srs.Write 将规则集写入文件（使用 RuleSetVersion1 版本）
// 4. 记录成功日志
func (s *SRSOut) writeFile(filename string, ruleset *option.PlainRuleSet) error {
	// 创建输出目录（如果不存在），权限为 0755
	if err := os.MkdirAll(s.OutputDir, 0755); err != nil {
		return err
	}

	// 创建文件
	f, err := os.Create(filepath.Join(s.OutputDir, filename))
	if err != nil {
		return err
	}
	defer f.Close()

	// 使用 srs.Write 将规则集写入文件（使用 RuleSetVersion1 版本）
	err = srs.Write(f, *ruleset, constant.RuleSetVersion1)
	if err != nil {
		return err
	}

	// 记录成功日志
	log.Printf("✅ [%s] %s --> %s", s.Type, filename, s.OutputDir)

	return nil
}
