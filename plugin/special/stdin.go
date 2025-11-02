// stdin.go 标准输入插件
// 从标准输入读取纯文本格式的 IP 和 CIDR
package special

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// TypeStdin 插件类型标识符
	TypeStdin = "stdin"
	// DescStdin 插件描述
	DescStdin = "Accept plaintext IP & CIDR from standard input, separated by newline"
)

func init() {
	// 注册输入转换器配置创建器
	lib.RegisterInputConfigCreator(TypeStdin, func(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
		return newStdin(action, data)
	})
	// 注册输入转换器
	lib.RegisterInputConverter(TypeStdin, &Stdin{
		Description: DescStdin,
	})
}

// newStdin 创建标准输入转换器
// action: 操作类型（add 或 remove）
// data: JSON 配置数据，包含 name（必需）和 onlyIPType（可选）
func newStdin(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
	var tmp struct {
		Name       string     `json:"name"`       // 条目名称（必需）
		OnlyIPType lib.IPType `json:"onlyIPType"` // 仅处理的 IP 类型（可选）
	}

	// 如果有配置数据，解析 JSON
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tmp); err != nil {
			return nil, err
		}
	}

	// 验证名称是否提供（必需参数）
	if tmp.Name == "" {
		return nil, fmt.Errorf("❌ [type %s | action %s] missing name", TypeStdin, action)
	}

	return &Stdin{
		Type:        TypeStdin,
		Action:      action,
		Description: DescStdin,
		Name:        tmp.Name,
		OnlyIPType:  tmp.OnlyIPType,
	}, nil
}

// Stdin 标准输入转换器结构
type Stdin struct {
	Type        string       // 转换器类型
	Action      lib.Action   // 操作类型
	Description string       // 描述信息
	Name        string       // 条目名称
	OnlyIPType  lib.IPType   // 仅处理的 IP 类型（如果指定，只处理该类型的 IP）
}

func (s *Stdin) GetType() string {
	return s.Type
}

func (s *Stdin) GetAction() lib.Action {
	return s.Action
}

func (s *Stdin) GetDescription() string {
	return s.Description
}

// Input 从标准输入读取 IP/CIDR 并添加到容器中
//
// 内部逻辑：
// 1. 创建新的条目，使用配置的名称
// 2. 使用扫描器逐行读取标准输入
// 3. 对每一行：
//    - 去除首尾空格
//    - 如果为空行，跳过
//    - 移除注释（#, //, /*）
//    - 再次去除空格，如果为空则跳过
//    - 尝试将行内容作为 IP/CIDR 添加到条目中
//    - 如果添加失败（格式错误），跳过该行继续处理下一行
// 4. 检查扫描器错误（如输入流关闭等）
// 5. 根据 OnlyIPType 配置确定要忽略的 IP 类型
// 6. 根据操作类型执行：
//    - ActionAdd: 将条目添加到容器
//    - ActionRemove: 从容器中移除条目的前缀
func (s *Stdin) Input(container lib.Container) (lib.Container, error) {
	// 创建新条目，使用配置的名称
	entry := lib.NewEntry(s.Name)

	// 使用扫描器从标准输入读取数据
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		// 获取并去除首尾空格
		line := strings.TrimSpace(scanner.Text())
		// 跳过空行
		if line == "" {
			continue
		}
		// 移除注释符号（支持 #, //, /*）
		line, _, _ = strings.Cut(line, "#")
		line, _, _ = strings.Cut(line, "//")
		line, _, _ = strings.Cut(line, "/*")
		// 再次去除空格
		line = strings.TrimSpace(line)
		// 如果去除注释后为空，跳过
		if line == "" {
			continue
		}

		// 尝试将行内容作为 IP/CIDR 添加到条目中
		// 如果格式错误，跳过该行继续处理下一行（不中断处理）
		if err := entry.AddPrefix(line); err != nil {
			continue
		}
	}

	// 检查扫描器是否有错误
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// 根据 OnlyIPType 配置确定要忽略的 IP 类型
	var ignoreIPType lib.IgnoreIPOption
	switch s.OnlyIPType {
	case lib.IPv4:
		// 如果只处理 IPv4，忽略 IPv6
		ignoreIPType = lib.IgnoreIPv6
	case lib.IPv6:
		// 如果只处理 IPv6，忽略 IPv4
		ignoreIPType = lib.IgnoreIPv4
	}

	// 根据操作类型执行相应操作
	switch s.Action {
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

	return container, nil
}
