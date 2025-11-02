// cutter.go 裁剪插件
// 用于从容器中移除指定的条目（用于删除之前步骤添加的数据）
package special

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// TypeCutter 插件类型标识符
	TypeCutter = "cutter"
	// DescCutter 插件描述
	DescCutter = "Remove data from previous steps"
)

func init() {
	// 注册输入转换器配置创建器
	lib.RegisterInputConfigCreator(TypeCutter, func(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
		return newCutter(action, data)
	})
	// 注册输入转换器
	lib.RegisterInputConverter(TypeCutter, &Cutter{
		Description: DescCutter,
	})
}

// newCutter 创建裁剪转换器
// action: 操作类型（必须是 remove，此插件只支持删除操作）
// data: JSON 配置数据，包含 wantedList（必需）和 onlyIPType（可选）
func newCutter(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
	var tmp struct {
		Want       []string   `json:"wantedList"` // 要删除的列表名称（必需）
		OnlyIPType lib.IPType `json:"onlyIPType"` // 仅处理的 IP 类型（可选）
	}

	// 如果有配置数据，解析 JSON
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tmp); err != nil {
			return nil, err
		}
	}

	// 验证操作类型：此插件只支持 remove 操作
	if action != lib.ActionRemove {
		return nil, fmt.Errorf("❌ [type %s] only supports `remove` action", TypeCutter)
	}

	// 过滤和构建想要的列表映射表
	wantList := make(map[string]bool)
	for _, want := range tmp.Want {
		// 转换为大写并去除空格
		if want = strings.ToUpper(strings.TrimSpace(want)); want != "" {
			wantList[want] = true
		}
	}

	// 验证想要的列表是否为空（必需参数）
	if len(wantList) == 0 {
		return nil, fmt.Errorf("❌ [type %s] wantedList must be specified", TypeCutter)
	}

	return &Cutter{
		Type:        TypeCutter,
		Action:      action,
		Description: DescCutter,
		Want:        wantList,
		OnlyIPType:  tmp.OnlyIPType,
	}, nil
}

// Cutter 裁剪转换器结构
type Cutter struct {
	Type        string           // 转换器类型
	Action      lib.Action       // 操作类型（必须是 remove）
	Description string           // 描述信息
	Want        map[string]bool  // 要删除的列表名称映射表（用于快速查找）
	OnlyIPType  lib.IPType       // 仅处理的 IP 类型（如果指定，只处理该类型的 IP）
}

func (c *Cutter) GetType() string {
	return c.Type
}

func (c *Cutter) GetAction() lib.Action {
	return c.Action
}

func (c *Cutter) GetDescription() string {
	return c.Description
}

// Input 从容器中移除指定的条目
//
// 内部逻辑：
// 1. 根据 OnlyIPType 配置确定要忽略的 IP 类型
// 2. 遍历容器中的所有条目：
//    - 如果指定了要删除的列表（Want），检查当前条目是否在列表中
//    - 如果不在列表中，跳过该条目
//    - 如果在列表中或 Want 为空（不会发生，因为创建时已验证），执行删除操作
// 3. 对每个匹配的条目，调用容器的 Remove 方法，使用 CaseRemoveEntry 模式完全删除条目
//    - 根据 ignoreIPType 配置，可能只删除特定类型的 IP（IPv4 或 IPv6）
//    - 如果 ignoreIPType 为空，完全删除整个条目
// 4. 如果删除过程中发生错误，返回错误
func (c *Cutter) Input(container lib.Container) (lib.Container, error) {
	// 根据 OnlyIPType 配置确定要忽略的 IP 类型
	var ignoreIPType lib.IgnoreIPOption
	switch c.OnlyIPType {
	case lib.IPv4:
		// 如果只处理 IPv4，忽略 IPv6（只删除 IPv4 部分）
		ignoreIPType = lib.IgnoreIPv6
	case lib.IPv6:
		// 如果只处理 IPv6，忽略 IPv4（只删除 IPv6 部分）
		ignoreIPType = lib.IgnoreIPv4
	}

	// 遍历容器中的所有条目
	for entry := range container.Loop() {
		// 如果指定了要删除的列表，检查当前条目是否在列表中
		// 如果不在列表中，跳过该条目
		if len(c.Want) > 0 && !c.Want[entry.GetName()] {
			continue
		}

		// 执行删除操作：完全删除条目（CaseRemoveEntry）
		// 根据 ignoreIPType 配置，可能只删除特定类型的 IP
		if err := container.Remove(entry, lib.CaseRemoveEntry, ignoreIPType); err != nil {
			return nil, err
		}
	}

	return container, nil
}
