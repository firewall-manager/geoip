// lookup.go 查找插件
// 在容器中查找指定的 IP 或 CIDR
package special

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// TypeLookup 插件类型标识符
	TypeLookup = "lookup"
	// DescLookup 插件描述
	DescLookup = "Lookup specified IP or CIDR from various formats of data"
)

func init() {
	// 注册输出转换器配置创建器
	lib.RegisterOutputConfigCreator(TypeLookup, func(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
		return newLookup(action, data)
	})
	// 注册输出转换器
	lib.RegisterOutputConverter(TypeLookup, &Lookup{
		Description: DescLookup,
	})
}

// newLookup 创建查找转换器
// action: 操作类型（通常为 output）
// data: JSON 配置数据，包含 search（必需）和 searchList（可选）
func newLookup(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
	var tmp struct {
		Search     string   `json:"search"`     // 要查找的 IP 或 CIDR（必需）
		SearchList []string `json:"searchList"` // 要搜索的列表名称（可选，为空则搜索所有列表）
	}

	// 如果有配置数据，解析 JSON
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tmp); err != nil {
			return nil, err
		}
	}

	// 去除搜索目标的首尾空格
	tmp.Search = strings.TrimSpace(tmp.Search)
	// 验证搜索目标是否提供（必需参数）
	if tmp.Search == "" {
		return nil, fmt.Errorf("❌ [type %s | action %s] please specify an IP or a CIDR as search target", TypeLookup, action)
	}

	return &Lookup{
		Type:        TypeLookup,
		Action:      action,
		Description: DescLookup,
		Search:      tmp.Search,
		SearchList:  tmp.SearchList,
	}, nil
}

// Lookup 查找转换器结构
type Lookup struct {
	Type        string   // 转换器类型
	Action      lib.Action // 操作类型
	Description string   // 描述信息
	Search      string   // 要查找的 IP 或 CIDR
	SearchList  []string // 要搜索的列表名称（为空则搜索所有列表）
}

func (l *Lookup) GetType() string {
	return l.Type
}

func (l *Lookup) GetAction() lib.Action {
	return l.Action
}

func (l *Lookup) GetDescription() string {
	return l.Description
}

// Output 在容器中查找 IP 或 CIDR 并输出结果
//
// 内部逻辑：
// 1. 验证搜索目标是否为有效的 IP 或 CIDR
//    - 检查是否包含 "/" 来判断是 CIDR 还是 IP 地址
//    - 如果是 CIDR，使用 netip.ParsePrefix 解析并验证
//    - 如果是 IP，使用 netip.ParseAddr 解析并验证
//    - 如果解析失败，返回错误
// 2. 调用容器的 Lookup 方法在指定的列表中查找
//    - 如果指定了搜索列表，只在指定的列表中查找
//    - 如果没有指定搜索列表，在所有列表中查找
// 3. 根据查找结果输出：
//    - 如果找到，将匹配的列表名称排序后，用小写逗号连接输出
//    - 如果没有找到，输出 "false"
func (l *Lookup) Output(container lib.Container) error {
	// 验证搜索目标是否为有效的 IP 或 CIDR
	switch strings.Contains(l.Search, "/") {
	case true: // 包含 "/"，是 CIDR 格式
		// 尝试解析 CIDR，验证格式是否有效
		if _, err := netip.ParsePrefix(l.Search); err != nil {
			return errors.New("invalid IP or CIDR")
		}

	case false: // 不包含 "/"，是 IP 地址格式
		// 尝试解析 IP 地址，验证格式是否有效
		if _, err := netip.ParseAddr(l.Search); err != nil {
			return errors.New("invalid IP or CIDR")
		}
	}

	// 在容器中查找 IP 或 CIDR
	// 返回包含该 IP/CIDR 的列表名称切片、是否找到、错误信息
	lists, found, _ := container.Lookup(l.Search, l.SearchList...)
	if found {
		// 如果找到，对列表名称进行排序
		slices.Sort(lists)
		// 将列表名称转换为小写，用逗号连接并输出
		fmt.Println(strings.ToLower(strings.Join(lists, ",")))
	} else {
		// 如果没有找到，输出 "false"
		fmt.Println("false")
	}

	return nil
}
