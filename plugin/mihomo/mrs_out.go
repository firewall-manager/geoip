// mrs_out.go mihomo MRS 输出插件
// 将容器中的数据转换为 mihomo MRS（Meta Ruleset）格式并输出到文件
// MRS 是一种压缩的二进制格式，使用 zstd 压缩，包含 IP 地址范围信息
package mihomo

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
	"github.com/klauspost/compress/zstd"
	"go4.org/netipx"
)

const (
	// TypeMRSOut 插件类型标识符
	TypeMRSOut = "mihomoMRS"
	// DescMRSOut 插件描述
	DescMRSOut = "Convert data to mihomo MRS format"
)

var (
	// 默认输出目录路径
	defaultOutputDir = filepath.Join("./", "output", "mrs") // mihomo MRS 默认输出目录
)

func init() {
	// 注册 mihomo MRS 输出转换器配置创建器
	lib.RegisterOutputConfigCreator(TypeMRSOut, func(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
		return newMRSOut(action, data)
	})
	// 注册 mihomo MRS 输出转换器
	lib.RegisterOutputConverter(TypeMRSOut, &MRSOut{
		Description: DescMRSOut,
	})
}

// newMRSOut 创建 mihomo MRS 输出转换器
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
func newMRSOut(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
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

	return &MRSOut{
		Type:        TypeMRSOut,
		Action:      action,
		Description: DescMRSOut,
		OutputDir:   tmp.OutputDir,
		Want:        tmp.Want,
		Exclude:     tmp.Exclude,
		OnlyIPType:  tmp.OnlyIPType,
	}, nil
}

// MRSOut mihomo MRS 输出转换器结构
type MRSOut struct {
	Type        string       // 转换器类型
	Action      lib.Action   // 操作类型
	Description string       // 描述信息
	OutputDir   string       // 输出目录
	Want        []string     // 要输出的列表名称
	Exclude     []string     // 要排除的列表名称
	OnlyIPType  lib.IPType   // 仅输出的 IP 类型
}

func (m *MRSOut) GetType() string {
	return m.Type
}

func (m *MRSOut) GetAction() lib.Action {
	return m.Action
}

func (m *MRSOut) GetDescription() string {
	return m.Description
}

// Output 将容器中的数据输出为 mihomo MRS 格式文件
//
// 内部逻辑：
// 1. 调用 filterAndSortList 获取要输出的列表名称（已过滤和排序）
// 2. 遍历每个列表名称：
//    - 从容器中获取对应的条目
//    - 如果条目不存在，记录警告并跳过
//    - 调用 generate 生成 MRS 格式文件并写入
func (m *MRSOut) Output(container lib.Container) error {
	// 获取要输出的列表名称（已过滤和排序）
	for _, name := range m.filterAndSortList(container) {
		// 从容器中获取条目
		entry, found := container.GetEntry(name)
		if !found {
			// 如果条目不存在，记录警告并跳过
			log.Printf("❌ entry %s not found\n", name)
			continue
		}

		// 生成 MRS 格式文件并写入
		if err := m.generate(entry); err != nil {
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
func (m *MRSOut) filterAndSortList(container lib.Container) []string {
	// 构建排除映射表，用于快速判断列表是否应被排除
	excludeMap := make(map[string]bool)
	for _, exclude := range m.Exclude {
		// 转换为大写并去除空格
		if exclude = strings.ToUpper(strings.TrimSpace(exclude)); exclude != "" {
			excludeMap[exclude] = true
		}
	}

	// 如果指定了想要的列表，使用该列表
	wantList := make([]string, 0, len(m.Want))
	for _, want := range m.Want {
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

// generate 为条目生成 MRS 格式文件并写入
//
// 内部逻辑：
// 1. 根据 OnlyIPType 配置从条目中提取 IP 范围列表
//    - 如果 OnlyIPType 为 IPv4，忽略 IPv6
//    - 如果 OnlyIPType 为 IPv6，忽略 IPv4
//    - 如果 OnlyIPType 为空，包含所有类型
// 2. 验证是否至少有一个 IP 范围
// 3. 生成文件名（条目名称小写 + ".mrs"）
// 4. 调用 writeFile 将 IP 范围列表写入 MRS 格式文件
func (m *MRSOut) generate(entry *lib.Entry) error {
	// 根据 OnlyIPType 配置从条目中提取 IP 范围列表
	var ipRanges []netipx.IPRange
	var err error
	switch m.OnlyIPType {
	case lib.IPv4:
		// 仅提取 IPv4 IP 范围
		ipRanges, err = entry.MarshalIPRange(lib.IgnoreIPv6)
	case lib.IPv6:
		// 仅提取 IPv6 IP 范围
		ipRanges, err = entry.MarshalIPRange(lib.IgnoreIPv4)
	default:
		// 提取所有类型的 IP 范围
		ipRanges, err = entry.MarshalIPRange()
	}
	if err != nil {
		return err
	}

	// 验证是否至少有一个 IP 范围
	if len(ipRanges) == 0 {
		return fmt.Errorf("❌ [type %s | action %s] entry %s has no CIDR", m.Type, m.Action, entry.GetName())
	}

	// 生成文件名（条目名称转换为小写 + ".mrs"）
	filename := strings.ToLower(entry.GetName()) + ".mrs"
	// 将 IP 范围列表写入 MRS 格式文件
	if err := m.writeFile(filename, ipRanges); err != nil {
		return err
	}

	return nil
}

// writeFile 将 IP 范围列表写入 MRS 格式文件
//
// 内部逻辑：
// 1. 创建输出目录（如果不存在）
// 2. 创建文件
// 3. 调用 convertToMrs 将 IP 范围列表转换为 MRS 格式并写入文件
// 4. 记录成功日志
func (m *MRSOut) writeFile(filename string, ipRanges []netipx.IPRange) error {
	// 创建输出目录（如果不存在），权限为 0755
	if err := os.MkdirAll(m.OutputDir, 0755); err != nil {
		return err
	}

	// 创建文件
	f, err := os.Create(filepath.Join(m.OutputDir, filename))
	if err != nil {
		return err
	}
	defer f.Close()

	// 将 IP 范围列表转换为 MRS 格式并写入文件
	err = m.convertToMrs(ipRanges, f)
	if err != nil {
		return err
	}

	// 记录成功日志
	log.Printf("✅ [%s] %s --> %s", m.Type, filename, m.OutputDir)

	return nil
}

// convertToMrs 将 IP 范围列表转换为 MRS 格式并写入
//
// MRS 文件格式（使用 zstd 压缩）：
// 1. 头部（4 字节）：魔数 "MRS" + 版本号（1 = MRSv1）
// 2. 行为（1 字节）：规则行为类型（1 = IPCIDR）
// 3. 计数（8 字节，大端）：规则数量（保留字段）
// 4. 额外数据长度（8 字节，大端）：额外数据的长度（保留字段，用于未来扩展）
// 5. 额外数据（可选，根据长度写入，当前为空）
// 6. 规则版本（1 字节）：规则格式版本（1 = v1）
// 7. 规则长度（8 字节，大端）：IP 范围数量
// 8. 规则列表：
//    - 每个规则包含两个 IP 地址（各 16 字节，大端）：
//      * 起始 IP 地址（from）
//      * 结束 IP 地址（to）
//
// 内部逻辑：
// 1. 创建 zstd 压缩器
// 2. 写入文件头（魔数）
// 3. 写入行为类型（IPCIDR = 1）
// 4. 写入计数（IP 范围数量，保留字段）
// 5. 写入额外数据长度（0，保留字段）
// 6. 写入规则版本（1）
// 7. 写入规则长度（IP 范围数量）
// 8. 遍历每个 IP 范围，写入起始 IP 和结束 IP（各 16 字节，大端）
func (m *MRSOut) convertToMrs(ipRanges []netipx.IPRange, w io.Writer) (err error) {
	// 创建 zstd 压缩器
	encoder, err := zstd.NewWriter(w)
	if err != nil {
		return err
	}
	defer encoder.Close()

	// 写入文件头（魔数）
	_, err = encoder.Write(mrsMagicBytes[:])
	if err != nil {
		return err
	}

	// 写入行为类型（RuleBehavior IPCIDR = 1）
	_, err = encoder.Write([]byte{1})
	if err != nil {
		return err
	}

	// 写入计数（IP 范围数量，保留字段）
	count := int64(len(ipRanges))
	err = binary.Write(encoder, binary.BigEndian, count)
	if err != nil {
		return err
	}

	// 写入额外数据长度（0，保留字段，用于未来扩展）
	var extra []byte
	err = binary.Write(encoder, binary.BigEndian, int64(len(extra)))
	if err != nil {
		return err
	}
	// 如果长度 > 0，写入额外数据（当前为空，不会执行）
	_, err = encoder.Write(extra)
	if err != nil {
		return err
	}

	//
	// 规则部分
	//
	// 写入规则版本（1）
	_, err = encoder.Write([]byte{1})
	if err != nil {
		return err
	}

	// 写入规则长度（IP 范围数量）
	err = binary.Write(encoder, binary.BigEndian, int64(len(ipRanges)))
	if err != nil {
		return err
	}

	// 遍历每个 IP 范围，写入起始 IP 和结束 IP
	for _, ipRange := range ipRanges {
		// 写入起始 IP 地址（16 字节，大端）
		err = binary.Write(encoder, binary.BigEndian, ipRange.From().As16())
		if err != nil {
			return err
		}

		// 写入结束 IP 地址（16 字节，大端）
		err = binary.Write(encoder, binary.BigEndian, ipRange.To().As16())
		if err != nil {
			return err
		}
	}

	return nil
}
