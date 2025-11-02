// entry.go 条目管理
// 管理单个 geoip 条目，包括名称和对应的 IPv4/IPv6 地址集合
package lib

import (
	"fmt"
	"net"
	"net/netip"
	"strings"

	"go4.org/netipx"
)

// Entry 条目结构
// 表示一个命名的 geoip 条目，包含 IPv4 和 IPv6 的地址集合
type Entry struct {
	name        string              // 条目名称（大写）
	ipv4Builder *netipx.IPSetBuilder // IPv4 地址集合构建器
	ipv6Builder *netipx.IPSetBuilder // IPv6 地址集合构建器
	ipv4Set     *netipx.IPSet        // IPv4 地址集合（构建完成后）
	ipv6Set     *netipx.IPSet        // IPv6 地址集合（构建完成后）
}

// NewEntry 创建新的条目实例
// name: 条目名称（将被转换为大写）
func NewEntry(name string) *Entry {
	return &Entry{
		name: strings.ToUpper(strings.TrimSpace(name)),
	}
}

// GetName 获取条目名称
func (e *Entry) GetName() string {
	return e.name
}

// hasIPv4Builder 检查是否有 IPv4 构建器
func (e *Entry) hasIPv4Builder() bool {
	return e.ipv4Builder != nil
}

// hasIPv6Builder 检查是否有 IPv6 构建器
func (e *Entry) hasIPv6Builder() bool {
	return e.ipv6Builder != nil
}

// hasIPv4Set 检查是否有 IPv4 集合
func (e *Entry) hasIPv4Set() bool {
	return e.ipv4Set != nil
}

// hasIPv6Set 检查是否有 IPv6 集合
func (e *Entry) hasIPv6Set() bool {
	return e.ipv6Set != nil
}

// GetIPv4Set 获取 IPv4 地址集合
// 如果构建器存在但集合未构建，会先构建集合
func (e *Entry) GetIPv4Set() (*netipx.IPSet, error) {
	if err := e.buildIPSet(); err != nil {
		return nil, err
	}

	if e.hasIPv4Set() {
		return e.ipv4Set, nil
	}

	return nil, fmt.Errorf("entry %s has no ipv4 set", e.GetName())
}

// GetIPv6Set 获取 IPv6 地址集合
// 如果构建器存在但集合未构建，会先构建集合
func (e *Entry) GetIPv6Set() (*netipx.IPSet, error) {
	if err := e.buildIPSet(); err != nil {
		return nil, err
	}

	if e.hasIPv6Set() {
		return e.ipv6Set, nil
	}

	return nil, fmt.Errorf("entry %s has no ipv6 set", e.GetName())
}

// processPrefix 处理前缀，将各种格式的 IP/CIDR 转换为标准的前缀格式
// 支持 net.IP, *net.IPNet, netip.Addr, *netip.Addr, netip.Prefix, *netip.Prefix, string 等格式
// 返回处理后的前缀、IP 类型和可能的错误
//
// 内部逻辑：
// 根据输入类型分别处理：
// 1. net.IP: 转换为 netip.Addr，取消映射后判断类型，创建 /32 (IPv4) 或 /128 (IPv6) 前缀
// 2. *net.IPNet: 转换为 netip.Prefix，取消映射后判断类型并返回
// 3. netip.Addr: 取消映射，判断类型，创建 /32 (IPv4) 或 /128 (IPv6) 前缀
// 4. *netip.Addr: 取消映射，判断类型，创建 /32 (IPv4) 或 /128 (IPv6) 前缀
// 5. netip.Prefix: 
//    - IPv4: 直接使用原前缀
//    - IPv4-mapped IPv6: 转换为 IPv4 前缀（减去 96 位）
//    - IPv6: 直接使用原前缀
// 6. *netip.Prefix: 同 netip.Prefix 处理
// 7. string: 
//    - 移除注释（#, //, /*）
//    - 如果是 CIDR: 解析 CIDR，转换为前缀
//    - 如果是 IP: 解析 IP，创建 /32 (IPv4) 或 /128 (IPv6) 前缀
func (e *Entry) processPrefix(src any) (*netip.Prefix, IPType, error) {
	switch src := src.(type) {
	case net.IP:
		// 将标准库的 IP 转换为 netip.Addr
		ip, ok := netipx.FromStdIP(src)
		if !ok {
			return nil, "", ErrInvalidIP
		}
		// 取消映射（将 IPv4-mapped IPv6 地址转换为 IPv4）
		ip = ip.Unmap()
		switch {
		case ip.Is4():
			// IPv4 地址，创建 /32 前缀（单个地址）
			prefix := netip.PrefixFrom(ip, 32)
			return &prefix, IPv4, nil
		case ip.Is6():
			// IPv6 地址，创建 /128 前缀（单个地址）
			prefix := netip.PrefixFrom(ip, 128)
			return &prefix, IPv6, nil
		default:
			return nil, "", ErrInvalidIPLength
		}

	case *net.IPNet:
		// 将标准库的 IPNet 转换为 netip.Prefix
		prefix, ok := netipx.FromStdIPNet(src)
		if !ok {
			return nil, "", ErrInvalidIPNet
		}
		// 获取前缀中的地址并取消映射
		ip := prefix.Addr().Unmap()
		switch {
		case ip.Is4():
			return &prefix, IPv4, nil
		case ip.Is6():
			return &prefix, IPv6, nil
		default:
			return nil, "", ErrInvalidIPLength
		}

	case netip.Addr:
		// 取消映射 netip.Addr
		src = src.Unmap()
		switch {
		case src.Is4():
			// IPv4 地址，创建 /32 前缀
			prefix := netip.PrefixFrom(src, 32)
			return &prefix, IPv4, nil
		case src.Is6():
			// IPv6 地址，创建 /128 前缀
			prefix := netip.PrefixFrom(src, 128)
			return &prefix, IPv6, nil
		default:
			return nil, "", ErrInvalidIPLength
		}

	case *netip.Addr:
		// 取消映射 *netip.Addr（修改原值）
		*src = (*src).Unmap()
		switch {
		case src.Is4():
			// IPv4 地址，创建 /32 前缀
			prefix := netip.PrefixFrom(*src, 32)
			return &prefix, IPv4, nil
		case src.Is6():
			// IPv6 地址，创建 /128 前缀
			prefix := netip.PrefixFrom(*src, 128)
			return &prefix, IPv6, nil
		default:
			return nil, "", ErrInvalidIPLength
		}

	case netip.Prefix:
		// 处理 netip.Prefix
		ip := src.Addr()
		switch {
		case ip.Is4():
			// IPv4 前缀，使用原前缀位数
			prefix, err := ip.Prefix(src.Bits())
			if err != nil {
				return nil, "", ErrInvalidPrefix
			}
			return &prefix, IPv4, nil
		case ip.Is4In6():
			// IPv4-mapped IPv6 地址，需要转换为 IPv4 前缀
			ip = ip.Unmap()
			bits := src.Bits()
			// IPv4-mapped IPv6 前缀位数必须至少为 96
			if bits < 96 {
				return nil, "", ErrInvalidPrefix
			}
			// 减去 96 位得到对应的 IPv4 前缀位数
			prefix, err := ip.Prefix(bits - 96)
			if err != nil {
				return nil, "", ErrInvalidPrefix
			}
			return &prefix, IPv4, nil
		case ip.Is6():
			// IPv6 前缀，使用原前缀位数
			prefix, err := ip.Prefix(src.Bits())
			if err != nil {
				return nil, "", ErrInvalidPrefix
			}
			return &prefix, IPv6, nil
		default:
			return nil, "", ErrInvalidIPLength
		}

	case *netip.Prefix:
		// 处理 *netip.Prefix（逻辑同 netip.Prefix）
		ip := src.Addr()
		switch {
		case ip.Is4():
			// IPv4 前缀
			prefix, err := ip.Prefix(src.Bits())
			if err != nil {
				return nil, "", ErrInvalidPrefix
			}
			return &prefix, IPv4, nil
		case ip.Is4In6():
			// IPv4-mapped IPv6 地址，转换为 IPv4 前缀
			ip = ip.Unmap()
			bits := src.Bits()
			if bits < 96 {
				return nil, "", ErrInvalidPrefix
			}
			prefix, err := ip.Prefix(bits - 96)
			if err != nil {
				return nil, "", ErrInvalidPrefix
			}
			return &prefix, IPv4, nil
		case ip.Is6():
			// IPv6 前缀
			prefix, err := ip.Prefix(src.Bits())
			if err != nil {
				return nil, "", ErrInvalidPrefix
			}
			return &prefix, IPv6, nil
		default:
			return nil, "", ErrInvalidIPLength
		}

	case string:
		// 处理字符串格式，先移除可能的注释
		// 移除 # 开头的注释
		src, _, _ = strings.Cut(src, "#")
		// 移除 // 开头的注释
		src, _, _ = strings.Cut(src, "//")
		// 移除 /* 开头的注释
		src, _, _ = strings.Cut(src, "/*")
		// 去除首尾空格
		src = strings.TrimSpace(src)
		// 如果去除注释后为空，返回注释行错误
		if src == "" {
			return nil, "", ErrCommentLine
		}

		switch strings.Contains(src, "/") {
		case true: // 包含 "/"，是 CIDR 格式
			// 解析 CIDR 字符串
			ip, network, err := net.ParseCIDR(src)
			if err != nil {
				return nil, "", ErrInvalidCIDR
			}
			// 转换为 netip.Addr
			addr, ok := netipx.FromStdIP(ip)
			if !ok {
				return nil, "", ErrInvalidIP
			}
			// 检查是否为无效的 IPv4-mapped IPv6 地址
			if addr.Unmap().Is4() && strings.Contains(network.String(), "::") {
				return nil, "", ErrInvalidCIDR
			}
			// 将 IPNet 转换为 netip.Prefix
			prefix, ok := netipx.FromStdIPNet(network)
			if !ok {
				return nil, "", ErrInvalidIPNet
			}

			// 获取前缀中的地址并取消映射
			addr = prefix.Addr().Unmap()
			switch {
			case addr.Is4():
				return &prefix, IPv4, nil
			case addr.Is6():
				return &prefix, IPv6, nil
			default:
				return nil, "", ErrInvalidIPLength
			}

		case false: // 不包含 "/"，是 IP 地址格式
			// 解析 IP 地址字符串
			ip, err := netip.ParseAddr(src)
			if err != nil {
				return nil, "", ErrInvalidIP
			}
			// 取消映射
			ip = ip.Unmap()
			switch {
			case ip.Is4():
				// IPv4 地址，创建 /32 前缀
				prefix := netip.PrefixFrom(ip, 32)
				return &prefix, IPv4, nil
			case ip.Is6():
				// IPv6 地址，创建 /128 前缀
				prefix := netip.PrefixFrom(ip, 128)
				return &prefix, IPv6, nil
			default:
				return nil, "", ErrInvalidIPLength
			}
		}
	}

	// 如果不匹配任何类型，返回错误
	return nil, "", ErrInvalidPrefixType
}

// add 向前缀构建器中添加前缀
func (e *Entry) add(prefix *netip.Prefix, ipType IPType) error {
	switch ipType {
	case IPv4:
		if !e.hasIPv4Builder() {
			e.ipv4Builder = new(netipx.IPSetBuilder)
		}
		e.ipv4Builder.AddPrefix(*prefix)
	case IPv6:
		if !e.hasIPv6Builder() {
			e.ipv6Builder = new(netipx.IPSetBuilder)
		}
		e.ipv6Builder.AddPrefix(*prefix)
	default:
		return ErrInvalidIPType
	}

	return nil
}

// remove 从前缀构建器中移除前缀
func (e *Entry) remove(prefix *netip.Prefix, ipType IPType) error {
	switch ipType {
	case IPv4:
		if e.hasIPv4Builder() {
			e.ipv4Builder.RemovePrefix(*prefix)
		}
	case IPv6:
		if e.hasIPv6Builder() {
			e.ipv6Builder.RemovePrefix(*prefix)
		}
	default:
		return ErrInvalidIPType
	}

	return nil
}

// AddPrefix 添加前缀到条目（支持多种输入格式）
// cidr: 可以是 net.IP, *net.IPNet, netip.Addr, *netip.Addr, netip.Prefix, *netip.Prefix, string 等格式
//
// 内部逻辑：
// 1. 调用 processPrefix 将输入转换为标准前缀格式
// 2. 如果处理失败且不是注释行错误，返回错误
// 3. 调用内部 add 方法将前缀添加到相应的构建器中
func (e *Entry) AddPrefix(cidr any) error {
	// 处理前缀，转换为标准格式
	prefix, ipType, err := e.processPrefix(cidr)
	// 如果不是注释行错误，返回错误（注释行会被忽略）
	if err != nil && err != ErrCommentLine {
		return err
	}
	// 将前缀添加到构建器
	if err := e.add(prefix, ipType); err != nil {
		return err
	}
	return nil
}

// RemovePrefix 从条目中移除前缀
// cidr: CIDR 字符串格式
//
// 内部逻辑：
// 1. 调用 processPrefix 将 CIDR 字符串转换为标准前缀格式
// 2. 如果处理失败且不是注释行错误，返回错误
// 3. 调用内部 remove 方法从相应的构建器中移除前缀
func (e *Entry) RemovePrefix(cidr string) error {
	// 处理前缀，转换为标准格式
	prefix, ipType, err := e.processPrefix(cidr)
	// 如果不是注释行错误，返回错误（注释行会被忽略）
	if err != nil && err != ErrCommentLine {
		return err
	}
	// 从构建器中移除前缀
	if err := e.remove(prefix, ipType); err != nil {
		return err
	}
	return nil
}

// buildIPSet 构建 IP 集合（从构建器生成最终的 IP 集合）
// 如果构建器存在但集合未构建，则构建集合
//
// 内部逻辑：
// 1. 检查是否有 IPv4 构建器且尚未构建 IPv4 集合，如果有则构建
// 2. 检查是否有 IPv6 构建器且尚未构建 IPv6 集合，如果有则构建
// 3. 构建操作会从构建器生成不可变的 IP 集合，用于后续的查找和序列化操作
func (e *Entry) buildIPSet() error {
	// 如果存在 IPv4 构建器但尚未构建 IPv4 集合，则构建
	if e.hasIPv4Builder() && !e.hasIPv4Set() {
		ipv4set, err := e.ipv4Builder.IPSet()
		if err != nil {
			return err
		}
		e.ipv4Set = ipv4set
	}

	// 如果存在 IPv6 构建器但尚未构建 IPv6 集合，则构建
	if e.hasIPv6Builder() && !e.hasIPv6Set() {
		ipv6set, err := e.ipv6Builder.IPSet()
		if err != nil {
			return err
		}
		e.ipv6Set = ipv6set
	}

	return nil
}

// MarshalPrefix 将条目序列化为前缀切片
// opts: 可选项，用于忽略特定的 IP 类型
// 返回值：前缀切片和错误信息
//
// 内部逻辑：
// 1. 解析可选项，确定要忽略的 IP 类型（IPv4 或 IPv6）
// 2. 根据忽略选项设置禁用标志
// 3. 构建 IP 集合（如果尚未构建）
// 4. 创建前缀切片（预分配容量为 1024）
// 5. 根据禁用标志，将 IPv4 和/或 IPv6 的前缀添加到切片中
// 6. 如果结果为空，返回错误；否则返回前缀切片
func (e *Entry) MarshalPrefix(opts ...IgnoreIPOption) ([]netip.Prefix, error) {
	// 解析可选项，确定要忽略的 IP 类型
	var ignoreIPType IPType
	for _, opt := range opts {
		if opt != nil {
			ignoreIPType = opt()
		}
	}
	// 根据忽略选项设置禁用标志
	disableIPv4, disableIPv6 := false, false
	switch ignoreIPType {
	case IPv4:
		disableIPv4 = true // 忽略 IPv4
	case IPv6:
		disableIPv6 = true // 忽略 IPv6
	}

	// 构建 IP 集合（如果尚未构建）
	if err := e.buildIPSet(); err != nil {
		return nil, err
	}

	// 创建前缀切片，预分配容量为 1024
	prefixes := make([]netip.Prefix, 0, 1024)

	// 如果不禁用 IPv4 且有 IPv4 集合，添加所有 IPv4 前缀
	if !disableIPv4 && e.hasIPv4Set() {
		prefixes = append(prefixes, e.ipv4Set.Prefixes()...)
	}

	// 如果不禁用 IPv6 且有 IPv6 集合，添加所有 IPv6 前缀
	if !disableIPv6 && e.hasIPv6Set() {
		prefixes = append(prefixes, e.ipv6Set.Prefixes()...)
	}

	// 如果结果不为空，返回前缀切片
	if len(prefixes) > 0 {
		return prefixes, nil
	}

	// 如果结果为空，返回错误
	return nil, fmt.Errorf("entry %s has no prefix", e.GetName())
}

// MarshalIPRange 将条目序列化为 IP 范围切片
// opts: 可选项，用于忽略特定的 IP 类型
// 返回值：IP 范围切片和错误信息
//
// 内部逻辑：
// 1. 解析可选项，确定要忽略的 IP 类型（IPv4 或 IPv6）
// 2. 根据忽略选项设置禁用标志
// 3. 构建 IP 集合（如果尚未构建）
// 4. 创建 IP 范围切片（预分配容量为 1024）
// 5. 根据禁用标志，将 IPv4 和/或 IPv6 的 IP 范围添加到切片中
// 6. 如果结果为空，返回错误；否则返回 IP 范围切片
func (e *Entry) MarshalIPRange(opts ...IgnoreIPOption) ([]netipx.IPRange, error) {
	// 解析可选项，确定要忽略的 IP 类型
	var ignoreIPType IPType
	for _, opt := range opts {
		if opt != nil {
			ignoreIPType = opt()
		}
	}
	// 根据忽略选项设置禁用标志
	disableIPv4, disableIPv6 := false, false
	switch ignoreIPType {
	case IPv4:
		disableIPv4 = true // 忽略 IPv4
	case IPv6:
		disableIPv6 = true // 忽略 IPv6
	}

	// 构建 IP 集合（如果尚未构建）
	if err := e.buildIPSet(); err != nil {
		return nil, err
	}

	// 创建 IP 范围切片，预分配容量为 1024
	ipranges := make([]netipx.IPRange, 0, 1024)

	// 如果不禁用 IPv4 且有 IPv4 集合，添加所有 IPv4 IP 范围
	if !disableIPv4 && e.hasIPv4Set() {
		ipranges = append(ipranges, e.ipv4Set.Ranges()...)
	}

	// 如果不禁用 IPv6 且有 IPv6 集合，添加所有 IPv6 IP 范围
	if !disableIPv6 && e.hasIPv6Set() {
		ipranges = append(ipranges, e.ipv6Set.Ranges()...)
	}

	// 如果结果不为空，返回 IP 范围切片
	if len(ipranges) > 0 {
		return ipranges, nil
	}

	// 如果结果为空，返回错误
	return nil, fmt.Errorf("entry %s has no prefix", e.GetName())
}

// MarshalText 将条目序列化为文本格式（CIDR 字符串切片）
// opts: 可选项，用于忽略特定的 IP 类型
// 返回值：CIDR 字符串切片和错误信息
//
// 内部逻辑：
// 1. 解析可选项，确定要忽略的 IP 类型（IPv4 或 IPv6）
// 2. 根据忽略选项设置禁用标志
// 3. 构建 IP 集合（如果尚未构建）
// 4. 创建 CIDR 字符串切片（预分配容量为 1024）
// 5. 根据禁用标志，遍历 IPv4 和/或 IPv6 的前缀，将每个前缀转换为字符串并添加到切片中
// 6. 如果结果为空，返回错误；否则返回 CIDR 字符串切片
func (e *Entry) MarshalText(opts ...IgnoreIPOption) ([]string, error) {
	// 解析可选项，确定要忽略的 IP 类型
	var ignoreIPType IPType
	for _, opt := range opts {
		if opt != nil {
			ignoreIPType = opt()
		}
	}
	// 根据忽略选项设置禁用标志
	disableIPv4, disableIPv6 := false, false
	switch ignoreIPType {
	case IPv4:
		disableIPv4 = true // 忽略 IPv4
	case IPv6:
		disableIPv6 = true // 忽略 IPv6
	}

	// 构建 IP 集合（如果尚未构建）
	if err := e.buildIPSet(); err != nil {
		return nil, err
	}

	// 创建 CIDR 字符串切片，预分配容量为 1024
	cidrList := make([]string, 0, 1024)

	// 如果不禁用 IPv4 且有 IPv4 集合，遍历所有 IPv4 前缀并转换为字符串
	if !disableIPv4 && e.hasIPv4Set() {
		for _, prefix := range e.ipv4Set.Prefixes() {
			cidrList = append(cidrList, prefix.String())
		}
	}

	// 如果不禁用 IPv6 且有 IPv6 集合，遍历所有 IPv6 前缀并转换为字符串
	if !disableIPv6 && e.hasIPv6Set() {
		for _, prefix := range e.ipv6Set.Prefixes() {
			cidrList = append(cidrList, prefix.String())
		}
	}

	// 如果结果不为空，返回 CIDR 字符串切片
	if len(cidrList) > 0 {
		return cidrList, nil
	}

	// 如果结果为空，返回错误
	return nil, fmt.Errorf("entry %s has no prefix", e.GetName())
}
