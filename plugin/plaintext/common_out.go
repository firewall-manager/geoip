// common_out.go 纯文本输出插件的通用方法
// 包含各种格式文件的序列化和写入方法
package plaintext

import (
	"bytes"
	"encoding/json"
	"log"
	"net"
	"os"
	"path/filepath"

	"github.com/Loyalsoldier/geoip/lib"
)

var (
	// 默认输出目录路径
	defaultOutputDirForTextOut                  = filepath.Join("./", "output", "text")           // 纯文本格式默认输出目录
	defaultOutputDirForClashRuleSetClassicalOut = filepath.Join("./", "output", "clash", "classical") // Clash 经典规则集默认输出目录
	defaultOutputDirForClashRuleSetIPCIDROut    = filepath.Join("./", "output", "clash", "ipcidr")    // Clash IP/CIDR 规则集默认输出目录
	defaultOutputDirForSurgeRuleSetOut          = filepath.Join("./", "output", "surge")          // Surge 规则集默认输出目录
)

// TextOut 纯文本输出转换器结构（在此文件中定义，以便在 text_out.go 中使用）
type TextOut struct {
	Type        string       // 转换器类型
	Action      lib.Action   // 操作类型
	Description string       // 描述信息
	OutputDir   string       // 输出目录
	OutputExt   string       // 输出文件扩展名
	Want        []string     // 要输出的列表名称
	Exclude     []string     // 要排除的列表名称
	OnlyIPType  lib.IPType   // 仅输出的 IP 类型

	AddPrefixInLine string // 要在每行前添加的前缀
	AddSuffixInLine string // 要在每行后添加的后缀
}

// newTextOut 创建纯文本输出转换器
// iType: 转换器类型
// iDesc: 转换器描述
// action: 操作类型（通常为 output）
// data: JSON 配置数据，包含：
//   - outputDir: 输出目录（可选，为空则使用默认目录）
//   - outputExtension: 输出文件扩展名（可选，默认为 ".txt"）
//   - wantedList: 要输出的列表名称（可选）
//   - excludedList: 要排除的列表名称（可选）
//   - onlyIPType: 仅输出的 IP 类型（可选）
//   - addPrefixInLine: 要在每行前添加的前缀（可选）
//   - addSuffixInLine: 要在每行后添加的后缀（可选）
//
// 内部逻辑：
// 1. 解析 JSON 配置数据
// 2. 如果未指定输出目录，根据转换器类型设置默认目录
// 3. 如果未指定文件扩展名，默认为 ".txt"
// 4. 创建并返回转换器实例
func newTextOut(iType string, iDesc string, action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
	var tmp struct {
		OutputDir  string     `json:"outputDir"`        // 输出目录
		OutputExt  string     `json:"outputExtension"`  // 输出文件扩展名
		Want       []string   `json:"wantedList"`       // 要输出的列表名称
		Exclude    []string   `json:"excludedList"`     // 要排除的列表名称
		OnlyIPType lib.IPType `json:"onlyIPType"`       // 仅输出的 IP 类型

		AddPrefixInLine string `json:"addPrefixInLine"` // 要在每行前添加的前缀
		AddSuffixInLine string `json:"addSuffixInLine"` // 要在每行后添加的后缀
	}

	// 解析 JSON 配置数据
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tmp); err != nil {
			return nil, err
		}
	}

	// 如果未指定输出目录，根据转换器类型设置默认目录
	if tmp.OutputDir == "" {
		switch iType {
		case TypeTextOut:
			tmp.OutputDir = defaultOutputDirForTextOut
		case TypeClashRuleSetClassicalOut:
			tmp.OutputDir = defaultOutputDirForClashRuleSetClassicalOut
		case TypeClashRuleSetIPCIDROut:
			tmp.OutputDir = defaultOutputDirForClashRuleSetIPCIDROut
		case TypeSurgeRuleSetOut:
			tmp.OutputDir = defaultOutputDirForSurgeRuleSetOut
		}
	}

	// 如果未指定文件扩展名，默认为 ".txt"
	if tmp.OutputExt == "" {
		tmp.OutputExt = ".txt"
	}

	return &TextOut{
		Type:        iType,
		Action:      action,
		Description: iDesc,
		OutputDir:   tmp.OutputDir,
		OutputExt:   tmp.OutputExt,
		Want:        tmp.Want,
		Exclude:     tmp.Exclude,
		OnlyIPType:  tmp.OnlyIPType,

		AddPrefixInLine: tmp.AddPrefixInLine,
		AddSuffixInLine: tmp.AddSuffixInLine,
	}, nil
}

// marshalBytes 将条目序列化为字节数组
//
// 内部逻辑：
// 1. 根据 OnlyIPType 配置从条目中提取 CIDR 列表
//    - 如果 OnlyIPType 为 IPv4，忽略 IPv6
//    - 如果 OnlyIPType 为 IPv6，忽略 IPv4
//    - 如果 OnlyIPType 为空，包含所有类型
// 2. 根据转换器类型选择相应的序列化方法
// 3. 支持的格式：
//    - TypeTextOut: 纯文本格式
//    - TypeClashRuleSetClassicalOut: Clash 经典规则集格式
//    - TypeClashRuleSetIPCIDROut: Clash IP/CIDR 规则集格式
//    - TypeSurgeRuleSetOut: Surge 规则集格式
// 4. 返回序列化后的字节数组
func (t *TextOut) marshalBytes(entry *lib.Entry) ([]byte, error) {
	var err error

	// 根据 OnlyIPType 配置从条目中提取 CIDR 列表
	var entryCidr []string
	switch t.OnlyIPType {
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

	// 根据转换器类型选择相应的序列化方法
	var buf bytes.Buffer
	switch t.Type {
	case TypeTextOut:
		// 纯文本格式
		err = t.marshalBytesForTextOut(&buf, entryCidr)
	case TypeClashRuleSetClassicalOut:
		// Clash 经典规则集格式
		err = t.marshalBytesForClashRuleSetClassicalOut(&buf, entryCidr)
	case TypeClashRuleSetIPCIDROut:
		// Clash IP/CIDR 规则集格式
		err = t.marshalBytesForClashRuleSetIPCIDROut(&buf, entryCidr)
	case TypeSurgeRuleSetOut:
		// Surge 规则集格式
		err = t.marshalBytesForSurgeRuleSetOut(&buf, entryCidr)
	default:
		return nil, lib.ErrNotSupportedFormat
	}
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// marshalBytesForTextOut 将 CIDR 列表序列化为纯文本格式
//
// 内部逻辑：
// 1. 遍历 CIDR 列表
// 2. 对每个 CIDR：
//    - 如果配置了 AddPrefixInLine，写入前缀
//    - 写入 CIDR
//    - 如果配置了 AddSuffixInLine，写入后缀
//    - 写入换行符
func (t *TextOut) marshalBytesForTextOut(buf *bytes.Buffer, entryCidr []string) error {
	for _, cidr := range entryCidr {
		// 如果配置了行首前缀，写入前缀
		if t.AddPrefixInLine != "" {
			buf.WriteString(t.AddPrefixInLine)
		}
		// 写入 CIDR
		buf.WriteString(cidr)
		// 如果配置了行尾后缀，写入后缀
		if t.AddSuffixInLine != "" {
			buf.WriteString(t.AddSuffixInLine)
		}
		// 写入换行符
		buf.WriteString("\n")
	}
	return nil
}

// marshalBytesForClashRuleSetClassicalOut 将 CIDR 列表序列化为 Clash 经典规则集格式
//
// 内部逻辑：
// 1. 写入 "payload:" 头部
// 2. 遍历 CIDR 列表
// 3. 对每个 CIDR：
//    - 解析 CIDR 判断是 IPv4 还是 IPv6
//    - 如果是 IPv4，写入 "  - IP-CIDR,"，否则写入 "  - IP-CIDR6,"
//    - 写入 CIDR 和换行符
// 输出格式：
//   payload:
//     - IP-CIDR,162.208.16.0/24
//     - IP-CIDR6,2a0b:e40:1::/48
func (t *TextOut) marshalBytesForClashRuleSetClassicalOut(buf *bytes.Buffer, entryCidr []string) error {
	// 写入 YAML 头部
	buf.WriteString("payload:\n")
	// 遍历 CIDR 列表
	for _, cidr := range entryCidr {
		// 解析 CIDR 判断是 IPv4 还是 IPv6
		ip, _, err := net.ParseCIDR(cidr)
		if err != nil {
			return err
		}
		// 根据 IP 类型选择规则前缀
		if ip.To4() != nil {
			// IPv4，使用 IP-CIDR
			buf.WriteString("  - IP-CIDR,")
		} else {
			// IPv6，使用 IP-CIDR6
			buf.WriteString("  - IP-CIDR6,")
		}
		// 写入 CIDR 和换行符
		buf.WriteString(cidr)
		buf.WriteString("\n")
	}

	return nil
}

// marshalBytesForClashRuleSetIPCIDROut 将 CIDR 列表序列化为 Clash IP/CIDR 规则集格式
//
// 内部逻辑：
// 1. 写入 "payload:" 头部
// 2. 遍历 CIDR 列表
// 3. 对每个 CIDR，写入 YAML 列表项格式："  - 'CIDR'"
// 输出格式：
//   payload:
//     - '162.208.16.0/24'
//     - '2a0b:e40:1::/48'
func (t *TextOut) marshalBytesForClashRuleSetIPCIDROut(buf *bytes.Buffer, entryCidr []string) error {
	// 写入 YAML 头部
	buf.WriteString("payload:\n")
	// 遍历 CIDR 列表
	for _, cidr := range entryCidr {
		// 写入 YAML 列表项格式（使用单引号）
		buf.WriteString("  - '")
		buf.WriteString(cidr)
		buf.WriteString("'\n")
	}

	return nil
}

// marshalBytesForSurgeRuleSetOut 将 CIDR 列表序列化为 Surge 规则集格式
//
// 内部逻辑：
// 1. 遍历 CIDR 列表
// 2. 对每个 CIDR：
//    - 解析 CIDR 判断是 IPv4 还是 IPv6
//    - 如果是 IPv4，写入 "IP-CIDR,"，否则写入 "IP-CIDR6,"
//    - 写入 CIDR
//    - 如果配置了 AddSuffixInLine，写入后缀（通常为 ",no-resolve"）
//    - 写入换行符
// 输出格式：
//   IP-CIDR,162.208.16.0/24
//   IP-CIDR6,2a0b:e40:1::/48
func (t *TextOut) marshalBytesForSurgeRuleSetOut(buf *bytes.Buffer, entryCidr []string) error {
	// 遍历 CIDR 列表
	for _, cidr := range entryCidr {
		// 解析 CIDR 判断是 IPv4 还是 IPv6
		ip, _, err := net.ParseCIDR(cidr)
		if err != nil {
			return err
		}
		// 根据 IP 类型选择规则前缀
		if ip.To4() != nil {
			// IPv4，使用 IP-CIDR
			buf.WriteString("IP-CIDR,")
		} else {
			// IPv6，使用 IP-CIDR6
			buf.WriteString("IP-CIDR6,")
		}
		// 写入 CIDR
		buf.WriteString(cidr)
		// 如果配置了行尾后缀，写入后缀（通常为 ",no-resolve"）
		if t.AddSuffixInLine != "" {
			buf.WriteString(t.AddSuffixInLine)
		}
		// 写入换行符
		buf.WriteString("\n")
	}

	return nil
}

// writeFile 将数据写入文件
//
// 内部逻辑：
// 1. 创建输出目录（如果不存在）
// 2. 将数据写入文件（文件路径为 OutputDir/filename）
// 3. 记录成功日志
func (t *TextOut) writeFile(filename string, data []byte) error {
	// 创建输出目录（如果不存在），权限为 0755
	if err := os.MkdirAll(t.OutputDir, 0755); err != nil {
		return err
	}

	// 将数据写入文件，权限为 0644
	if err := os.WriteFile(filepath.Join(t.OutputDir, filename), data, 0644); err != nil {
		return err
	}

	// 记录成功日志
	log.Printf("✅ [%s] %s --> %s", t.Type, filename, t.OutputDir)

	return nil
}
