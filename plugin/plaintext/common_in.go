// common_in.go 纯文本输入插件的通用方法
// 包含各种格式文件的扫描和解析方法
package plaintext

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
	"github.com/tidwall/gjson"
	"gopkg.in/yaml.v2"
)

// TextIn 纯文本输入转换器结构（在此文件中定义，以便在 text_in.go 中使用）
type TextIn struct {
	Type        string       // 转换器类型
	Action      lib.Action   // 操作类型
	Description string       // 描述信息
	Name        string       // 条目名称
	URI         string       // 文件 URI
	IPOrCIDR    []string     // IP/CIDR 列表
	InputDir    string       // 输入目录
	Want        map[string]bool // 想要的列表映射表
	OnlyIPType  lib.IPType   // 仅处理的 IP 类型

	JSONPath             []string // JSON 路径（用于 JSON 输入）
	RemovePrefixesInLine []string // 要从行首移除的前缀
	RemoveSuffixesInLine []string // 要从行尾移除的后缀
}

// scanFile 根据转换器类型扫描文件内容并添加到条目中
//
// 内部逻辑：
// 1. 根据转换器类型（Type）选择相应的扫描方法
// 2. 支持的格式：
//    - TypeTextIn: 纯文本格式
//    - TypeJSONIn: JSON 格式
//    - TypeClashRuleSetClassicalIn: Clash 经典规则集格式
//    - TypeClashRuleSetIPCIDRIn: Clash IP/CIDR 规则集格式
//    - TypeSurgeRuleSetIn: Surge 规则集格式
// 3. 调用对应的扫描方法处理文件内容
func (t *TextIn) scanFile(reader io.Reader, entry *lib.Entry) error {
	var err error
	switch t.Type {
	case TypeTextIn:
		// 纯文本格式
		err = t.scanFileForTextIn(reader, entry)
	case TypeJSONIn:
		// JSON 格式
		err = t.scanFileForJSONIn(reader, entry)
	case TypeClashRuleSetClassicalIn:
		// Clash 经典规则集格式
		err = t.scanFileForClashClassicalRuleSetIn(reader, entry)
	case TypeClashRuleSetIPCIDRIn:
		// Clash IP/CIDR 规则集格式
		err = t.scanFileForClashIPCIDRRuleSetIn(reader, entry)
	case TypeSurgeRuleSetIn:
		// Surge 规则集格式
		err = t.scanFileForSurgeRuleSetIn(reader, entry)
	default:
		return lib.ErrNotSupportedFormat
	}

	return err
}

// scanFileForTextIn 扫描纯文本格式文件
//
// 内部逻辑：
// 1. 使用扫描器逐行读取文件
// 2. 对每一行：
//    - 移除注释（#, //, /*）
//    - 去除首尾空格，如果为空则跳过
//    - 转换为小写
//    - 根据配置移除行首前缀（RemovePrefixesInLine）
//    - 根据配置移除行尾后缀（RemoveSuffixesInLine）
//    - 再次去除空格，如果为空则跳过
//    - 将行内容作为 IP/CIDR 添加到条目中
// 3. 检查扫描器错误
func (t *TextIn) scanFileForTextIn(reader io.Reader, entry *lib.Entry) error {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()

		// 移除注释符号（支持 #, //, /*）
		line, _, _ = strings.Cut(line, "#")
		line, _, _ = strings.Cut(line, "//")
		line, _, _ = strings.Cut(line, "/*")
		line = strings.TrimSpace(line)
		// 如果去除注释后为空，跳过
		if line == "" {
			continue
		}

		// 转换为小写
		line = strings.ToLower(line)
		// 根据配置移除行首前缀
		for _, prefix := range t.RemovePrefixesInLine {
			line = strings.TrimSpace(strings.TrimPrefix(line, strings.ToLower(strings.TrimSpace(prefix))))
		}
		// 根据配置移除行尾后缀
		for _, suffix := range t.RemoveSuffixesInLine {
			line = strings.TrimSpace(strings.TrimSuffix(line, strings.ToLower(strings.TrimSpace(suffix))))
		}
		line = strings.TrimSpace(line)
		// 如果去除前缀/后缀后为空，跳过
		if line == "" {
			continue
		}

		// 将行内容作为 IP/CIDR 添加到条目中
		if err := entry.AddPrefix(line); err != nil {
			return err
		}
	}
	// 检查扫描器是否有错误
	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}

// readClashRuleSetYAMLFile 读取 Clash 规则集 YAML 文件
//
// 内部逻辑：
// 1. 读取文件所有内容
// 2. 使用 YAML 解析器解析文件内容
// 3. 提取 payload 字段中的字符串列表
// 4. 返回 payload 列表
func (t *TextIn) readClashRuleSetYAMLFile(reader io.Reader) ([]string, error) {
	var payload struct {
		Payload []string `yaml:"payload"` // Clash 规则集的 payload 字段
	}

	// 读取文件所有内容
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	// 解析 YAML 格式
	if err := yaml.Unmarshal(data, &payload); err != nil {
		return nil, err
	}

	return payload.Payload, nil
}

// scanFileForClashIPCIDRRuleSetIn 扫描 Clash IP/CIDR 规则集格式文件
//
// 内部逻辑：
// 1. 读取 Clash 规则集 YAML 文件
// 2. 遍历 payload 列表中的每个 CIDR 字符串
// 3. 去除空格，如果为空则跳过
// 4. 将 CIDR 添加到条目中
func (t *TextIn) scanFileForClashIPCIDRRuleSetIn(reader io.Reader, entry *lib.Entry) error {
	// 读取 Clash 规则集 YAML 文件
	payload, err := t.readClashRuleSetYAMLFile(reader)
	if err != nil {
		return err
	}

	// 遍历 payload 列表
	for _, cidrStr := range payload {
		cidrStr = strings.TrimSpace(cidrStr)
		// 如果为空，跳过
		if cidrStr == "" {
			continue
		}
		// 将 CIDR 添加到条目中
		if err := entry.AddPrefix(cidrStr); err != nil {
			return err
		}
	}

	return nil
}

// scanFileForClashClassicalRuleSetIn 扫描 Clash 经典规则集格式文件
//
// 内部逻辑：
// 1. 读取 Clash 规则集 YAML 文件
// 2. 遍历 payload 列表中的每一行
// 3. 转换为小写并去除空格，如果为空则跳过
// 4. 检查行是否以 "ip-cidr," 或 "ip-cidr6," 开头
// 5. 如果是，提取逗号后的 CIDR 部分（第二个字段）
// 6. 去除空格后添加到条目中
// 格式示例：
//   - IP-CIDR,162.208.16.0/24
//   - IP-CIDR6,2a0b:e40:1::/48
//   - IP-CIDR,162.208.16.0/24,no-resolve
func (t *TextIn) scanFileForClashClassicalRuleSetIn(reader io.Reader, entry *lib.Entry) error {
	// 读取 Clash 规则集 YAML 文件
	payload, err := t.readClashRuleSetYAMLFile(reader)
	if err != nil {
		return err
	}

	// 遍历 payload 列表
	for _, line := range payload {
		// 转换为小写并去除空格
		line = strings.ToLower(strings.TrimSpace(line))
		// 如果为空，跳过
		if line == "" {
			continue
		}

		// 检查是否为 IP-CIDR 或 IP-CIDR6 规则
		// 格式示例：
		// IP-CIDR,162.208.16.0/24
		// IP-CIDR6,2a0b:e40:1::/48
		// IP-CIDR,162.208.16.0/24,no-resolve
		// IP-CIDR6,2a0b:e40:1::/48,no-resolve
		if strings.HasPrefix(line, "ip-cidr,") || strings.HasPrefix(line, "ip-cidr6,") {
			// 按逗号分割
			parts := strings.Split(line, ",")
			if len(parts) < 2 {
				continue
			}
			// 提取 CIDR（第二个字段）
			line = strings.TrimSpace(parts[1])
			if line == "" {
				continue
			}
			// 添加到条目中
			if err := entry.AddPrefix(line); err != nil {
				return err
			}
		}
	}

	return nil
}

// scanFileForSurgeRuleSetIn 扫描 Surge 规则集格式文件
//
// 内部逻辑：
// 1. 使用扫描器逐行读取文件
// 2. 对每一行：
//    - 移除注释（#, //, /*）
//    - 转换为小写并去除空格，如果为空则跳过
//    - 检查行是否以 "ip-cidr," 或 "ip-cidr6," 开头
//    - 如果是，提取逗号后的 CIDR 部分（第二个字段）
//    - 去除空格后添加到条目中
// 格式示例：
//   IP-CIDR,162.208.16.0/24
//   IP-CIDR6,2a0b:e40:1::/48
//   IP-CIDR,162.208.16.0/24,no-resolve
func (t *TextIn) scanFileForSurgeRuleSetIn(reader io.Reader, entry *lib.Entry) error {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()

		// 移除注释符号（支持 #, //, /*）
		line, _, _ = strings.Cut(line, "#")
		line, _, _ = strings.Cut(line, "//")
		line, _, _ = strings.Cut(line, "/*")
		// 转换为小写并去除空格
		line = strings.ToLower(strings.TrimSpace(line))
		// 如果为空，跳过
		if line == "" {
			continue
		}

		// 检查是否为 IP-CIDR 或 IP-CIDR6 规则
		// 格式示例：
		// IP-CIDR,162.208.16.0/24
		// IP-CIDR6,2a0b:e40:1::/48
		// IP-CIDR,162.208.16.0/24,no-resolve
		// IP-CIDR6,2a0b:e40:1::/48,no-resolve
		if strings.HasPrefix(line, "ip-cidr,") || strings.HasPrefix(line, "ip-cidr6,") {
			// 按逗号分割
			parts := strings.Split(line, ",")
			if len(parts) < 2 {
				continue
			}
			// 提取 CIDR（第二个字段）
			line = strings.TrimSpace(parts[1])
			if line == "" {
				continue
			}
			// 添加到条目中
			if err := entry.AddPrefix(line); err != nil {
				return err
			}
		}
	}
	// 检查扫描器是否有错误
	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}

// scanFileForJSONIn 扫描 JSON 格式文件
//
// 内部逻辑：
// 1. 读取文件所有内容
// 2. 验证 JSON 格式是否有效
// 3. 遍历配置的 JSON 路径列表（JSONPath）
// 4. 对每个路径，使用 gjson 提取数据
// 5. 将提取的数组中的每个元素（CIDR 字符串）添加到条目中
// JSON Path 语法参考：https://github.com/tidwall/gjson/blob/master/SYNTAX.md
func (t *TextIn) scanFileForJSONIn(reader io.Reader, entry *lib.Entry) error {
	// 读取文件所有内容
	data, err := io.ReadAll(reader)
	if err != nil {
		return err
	}

	// 验证 JSON 格式是否有效
	if !gjson.ValidBytes(data) {
		return fmt.Errorf("❌ [type %s | action %s] invalid JSON data", t.Type, t.Action)
	}

	// JSON Path 语法参考：
	// https://github.com/tidwall/gjson/blob/master/SYNTAX.md
	// 遍历配置的 JSON 路径列表
	for _, path := range t.JSONPath {
		path = strings.TrimSpace(path)

		// 使用 gjson 提取路径对应的数据
		result := gjson.GetBytes(data, path)
		// 将结果作为数组处理
		for _, cidr := range result.Array() {
			// 将每个元素（CIDR 字符串）添加到条目中
			if err := entry.AddPrefix(cidr.String()); err != nil {
				return err
			}
		}
	}

	return nil
}
