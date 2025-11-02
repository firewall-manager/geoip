// private.go 私有网络插件
// 提供预定义的局域网和私有网络 CIDR 列表
package special

import (
	"encoding/json"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// entryNamePrivate 私有网络条目的名称
	entryNamePrivate = "private"
	// TypePrivate 插件类型标识符
	TypePrivate = "private"
	// DescPrivate 插件描述
	DescPrivate = "Convert LAN and private network CIDR to other formats"
)

// privateCIDRs 预定义的私有网络 CIDR 列表
// 包括 IPv4 和 IPv6 的私有地址段、回环地址、链路本地地址、多播地址等
var privateCIDRs = []string{
	// IPv4 私有地址段
	"0.0.0.0/8",        // 本网络
	"10.0.0.0/8",       // 私有地址（RFC 1918）
	"100.64.0.0/10",    // 运营商级 NAT（RFC 6598）
	"127.0.0.0/8",      // 回环地址
	"169.254.0.0/16",   // 链路本地地址（RFC 3927）
	"172.16.0.0/12",    // 私有地址（RFC 1918）
	"192.0.0.0/24",     // IETF 协议分配（RFC 5736）
	"192.0.2.0/24",     // 文档和示例地址（RFC 5737）
	"192.88.99.0/24",   // 6to4 中继（RFC 3068）
	"192.168.0.0/16",   // 私有地址（RFC 1918）
	"198.18.0.0/15",    // 网络基准测试（RFC 2544）
	"198.51.100.0/24",  // 文档和示例地址（RFC 5737）
	"203.0.113.0/24",   // 文档和示例地址（RFC 5737）
	"224.0.0.0/4",      // 多播地址
	"240.0.0.0/4",      // 保留地址
	"255.255.255.255/32", // 广播地址
	// IPv6 私有地址段
	"::/128",    // 未指定地址
	"::1/128",   // 回环地址
	"fc00::/7",  // 唯一本地地址（RFC 4193）
	"ff00::/8",  // 多播地址
	"fe80::/10", // 链路本地地址
}

func init() {
	// 注册输入转换器配置创建器
	lib.RegisterInputConfigCreator(TypePrivate, func(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
		return newPrivate(action, data)
	})
	// 注册输入转换器
	lib.RegisterInputConverter(TypePrivate, &Private{
		Description: DescPrivate,
	})
}

// newPrivate 创建私有网络转换器
// action: 操作类型（add 或 remove）
// data: JSON 配置数据，包含 onlyIPType（可选）
func newPrivate(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
	var tmp struct {
		OnlyIPType lib.IPType `json:"onlyIPType"` // 仅处理的 IP 类型（可选）
	}

	// 如果有配置数据，解析 JSON
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tmp); err != nil {
			return nil, err
		}
	}

	return &Private{
		Type:        TypePrivate,
		Action:      action,
		Description: DescPrivate,
		OnlyIPType:  tmp.OnlyIPType,
	}, nil
}

// Private 私有网络转换器结构
type Private struct {
	Type        string       // 转换器类型
	Action      lib.Action   // 操作类型
	Description string       // 描述信息
	OnlyIPType  lib.IPType   // 仅处理的 IP 类型（如果指定，只处理该类型的 IP）
}

func (p *Private) GetType() string {
	return p.Type
}

func (p *Private) GetAction() lib.Action {
	return p.Action
}

func (p *Private) GetDescription() string {
	return p.Description
}

// Input 将预定义的私有网络 CIDR 添加到容器中
//
// 内部逻辑：
// 1. 检查容器中是否已存在名为 "private" 的条目
//    - 如果不存在，创建新条目
//    - 如果存在，使用现有条目
// 2. 遍历预定义的私有网络 CIDR 列表，将每个 CIDR 添加到条目中
//    - 如果添加失败，返回错误
// 3. 根据 OnlyIPType 配置确定要忽略的 IP 类型
// 4. 根据操作类型执行：
//    - ActionAdd: 将条目添加到容器（可能合并到现有条目）
//    - ActionRemove: 从容器中移除条目的前缀
func (p *Private) Input(container lib.Container) (lib.Container, error) {
	// 检查容器中是否已存在私有网络条目
	entry, found := container.GetEntry(entryNamePrivate)
	if !found {
		// 如果不存在，创建新条目
		entry = lib.NewEntry(entryNamePrivate)
	}

	// 遍历预定义的私有网络 CIDR 列表
	for _, cidr := range privateCIDRs {
		// 将每个 CIDR 添加到条目中
		if err := entry.AddPrefix(cidr); err != nil {
			return nil, err
		}
	}

	// 根据 OnlyIPType 配置确定要忽略的 IP 类型
	var ignoreIPType lib.IgnoreIPOption
	switch p.OnlyIPType {
	case lib.IPv4:
		// 如果只处理 IPv4，忽略 IPv6
		ignoreIPType = lib.IgnoreIPv6
	case lib.IPv6:
		// 如果只处理 IPv6，忽略 IPv4
		ignoreIPType = lib.IgnoreIPv4
	}

	// 根据操作类型执行相应操作
	switch p.Action {
	case lib.ActionAdd:
		// 添加操作：将条目添加到容器（如果条目已存在，会合并）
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
