// container.go 容器管理
// 提供 geoip 条目的存储、查找和管理功能
package lib

import (
	"fmt"
	"net/netip"
	"strings"

	"go4.org/netipx"
)

// Container 容器接口
// 管理多个 geoip 条目（Entry），提供添加、删除、查找等功能
type Container interface {
	// GetEntry 根据名称获取条目
	GetEntry(name string) (*Entry, bool)
	// Len 返回容器中条目的数量
	Len() int
	// Add 添加条目到容器（可选项控制忽略的 IP 类型）
	Add(entry *Entry, opts ...IgnoreIPOption) error
	// Remove 从容器中删除条目（可选项控制忽略的 IP 类型）
	Remove(entry *Entry, rCase CaseRemove, opts ...IgnoreIPOption) error
	// Loop 返回一个通道，用于遍历容器中的所有条目
	Loop() <-chan *Entry
	// Lookup 查找 IP 或 CIDR 在哪些列表中
	Lookup(ipOrCidr string, searchList ...string) ([]string, bool, error)
}

// container 容器实现
type container struct {
	entries map[string]*Entry // 条目映射表，键为条目名称（大写）
}

// NewContainer 创建新的容器实例
func NewContainer() Container {
	return &container{
		entries: make(map[string]*Entry),
	}
}

// isValid 检查容器是否有效
func (c *container) isValid() bool {
	return c.entries != nil
}

// GetEntry 根据名称获取条目（名称不区分大小写）
func (c *container) GetEntry(name string) (*Entry, bool) {
	if !c.isValid() {
		return nil, false
	}
	// 转换为大写并去除空格
	val, ok := c.entries[strings.ToUpper(strings.TrimSpace(name))]
	if !ok {
		return nil, false
	}
	return val, true
}

// Len 返回容器中条目的数量
func (c *container) Len() int {
	if !c.isValid() {
		return 0
	}
	return len(c.entries)
}

// Loop 返回一个通道用于遍历所有条目
// 使用 goroutine 异步发送条目，通道容量为 300
func (c *container) Loop() <-chan *Entry {
	ch := make(chan *Entry, 300)
	go func() {
		for _, val := range c.entries {
			ch <- val
		}
		close(ch)
	}()
	return ch
}

// Add 添加条目到容器
// 如果条目已存在，则合并其 IP 地址集合；如果不存在，则直接添加
// entry: 要添加的条目
// opts: 可选项，用于控制忽略的 IP 类型（如忽略 IPv4 或 IPv6）
//
// 内部逻辑：
// 1. 解析可选项，确定要忽略的 IP 类型
// 2. 获取条目的名称，检查容器中是否已存在同名条目
// 3. 如果条目已存在：
//    - 将新条目的构建器转换为 IP 集合
//    - 根据忽略选项，将新条目的 IP 集合合并到现有条目中
//    - 如果忽略 IPv4，则只合并 IPv6；如果忽略 IPv6，则只合并 IPv4；否则合并两者
// 4. 如果条目不存在：
//    - 根据忽略选项，清除相应类型的构建器
//    - 将条目添加到容器中
func (c *container) Add(entry *Entry, opts ...IgnoreIPOption) error {
	// 解析可选项，确定要忽略的 IP 类型
	var ignoreIPType IPType
	for _, opt := range opts {
		if opt != nil {
			ignoreIPType = opt()
		}
	}

	// 获取条目名称，检查容器中是否已存在同名条目
	name := entry.GetName()
	val, found := c.GetEntry(name)

	switch found {
	case true:
		// 条目已存在，需要合并 IP 地址集合
		var ipv4set, ipv6set *netipx.IPSet
		var err4, err6 error
		
		// 如果新条目有 IPv4 构建器，将其转换为 IP 集合
		if entry.hasIPv4Builder() {
			ipv4set, err4 = entry.ipv4Builder.IPSet()
			if err4 != nil {
				return err4
			}
		}
		
		// 如果新条目有 IPv6 构建器，将其转换为 IP 集合
		if entry.hasIPv6Builder() {
			ipv6set, err6 = entry.ipv6Builder.IPSet()
			if err6 != nil {
				return err6
			}
		}
		
		// 根据忽略选项，将新条目的 IP 集合合并到现有条目中
		switch ignoreIPType {
		case IPv4:
			// 忽略 IPv4，只合并 IPv6
			if !val.hasIPv6Builder() {
				val.ipv6Builder = new(netipx.IPSetBuilder)
			}
			val.ipv6Builder.AddSet(ipv6set)
		case IPv6:
			// 忽略 IPv6，只合并 IPv4
			if !val.hasIPv4Builder() {
				val.ipv4Builder = new(netipx.IPSetBuilder)
			}
			val.ipv4Builder.AddSet(ipv4set)
		default:
			// 不过滤，合并 IPv4 和 IPv6
			if !val.hasIPv4Builder() {
				val.ipv4Builder = new(netipx.IPSetBuilder)
			}
			if !val.hasIPv6Builder() {
				val.ipv6Builder = new(netipx.IPSetBuilder)
			}
			val.ipv4Builder.AddSet(ipv4set)
			val.ipv6Builder.AddSet(ipv6set)
		}

	case false:
		// 条目不存在，直接添加
		// 根据忽略选项，清除相应类型的构建器
		switch ignoreIPType {
		case IPv4:
			// 忽略 IPv4，清除 IPv4 构建器
			entry.ipv4Builder = nil
		case IPv6:
			// 忽略 IPv6，清除 IPv6 构建器
			entry.ipv6Builder = nil
		}
		// 将条目添加到容器中
		c.entries[name] = entry
	}

	return nil
}

// Remove 从容器中删除条目或条目的部分内容
// entry: 要删除的条目（用于指定要删除的内容）
// rCase: 删除模式（CaseRemovePrefix 删除前缀，CaseRemoveEntry 删除整个条目）
// opts: 可选项，用于控制忽略的 IP 类型
//
// 内部逻辑：
// 1. 获取条目名称，检查容器中是否存在该条目
// 2. 如果条目不存在，返回错误
// 3. 解析可选项，确定要忽略的 IP 类型
// 4. 根据删除模式执行不同的操作：
//    - CaseRemovePrefix: 从现有条目中移除指定条目的所有前缀
//      * 将指定条目的构建器转换为 IP 集合
//      * 根据忽略选项，从现有条目中移除相应类型的 IP 集合
//    - CaseRemoveEntry: 删除整个条目或部分类型
//      * 如果忽略 IPv4，则只清除 IPv6 构建器；如果忽略 IPv6，则只清除 IPv4 构建器
//      * 否则完全删除该条目
func (c *container) Remove(entry *Entry, rCase CaseRemove, opts ...IgnoreIPOption) error {
	// 获取条目名称，检查容器中是否存在
	name := entry.GetName()
	val, found := c.GetEntry(name)
	if !found {
		return fmt.Errorf("entry %s not found", name)
	}

	// 解析可选项，确定要忽略的 IP 类型
	var ignoreIPType IPType
	for _, opt := range opts {
		if opt != nil {
			ignoreIPType = opt()
		}
	}

	switch rCase {
	case CaseRemovePrefix:
		// 删除模式：从现有条目中移除指定条目的所有前缀
		var ipv4set, ipv6set *netipx.IPSet
		var err4, err6 error
		
		// 将指定条目的构建器转换为 IP 集合
		if entry.hasIPv4Builder() {
			ipv4set, err4 = entry.ipv4Builder.IPSet()
			if err4 != nil {
				return err4
			}
		}
		if entry.hasIPv6Builder() {
			ipv6set, err6 = entry.ipv6Builder.IPSet()
			if err6 != nil {
				return err6
			}
		}

		// 根据忽略选项，从现有条目中移除相应类型的 IP 集合
		switch ignoreIPType {
		case IPv4:
			// 忽略 IPv4，只移除 IPv6
			if !val.hasIPv6Builder() {
				val.ipv6Builder = new(netipx.IPSetBuilder)
			}
			val.ipv6Builder.RemoveSet(ipv6set)
		case IPv6:
			// 忽略 IPv6，只移除 IPv4
			if !val.hasIPv4Builder() {
				val.ipv4Builder = new(netipx.IPSetBuilder)
			}
			val.ipv4Builder.RemoveSet(ipv4set)
		default:
			// 不过滤，移除 IPv4 和 IPv6
			if !val.hasIPv4Builder() {
				val.ipv4Builder = new(netipx.IPSetBuilder)
			}
			if !val.hasIPv6Builder() {
				val.ipv6Builder = new(netipx.IPSetBuilder)
			}
			val.ipv4Builder.RemoveSet(ipv4set)
			val.ipv6Builder.RemoveSet(ipv6set)
		}

	case CaseRemoveEntry:
		// 删除模式：删除整个条目或部分类型
		switch ignoreIPType {
		case IPv4:
			// 忽略 IPv4，只清除 IPv6 构建器
			val.ipv6Builder = nil
		case IPv6:
			// 忽略 IPv6，只清除 IPv4 构建器
			val.ipv4Builder = nil
		default:
			// 不过滤，完全删除该条目
			delete(c.entries, name)
		}

	default:
		return fmt.Errorf("unknown remove case %d", rCase)
	}

	return nil
}

// Lookup 查找 IP 地址或 CIDR 在哪些列表中
// ipOrCidr: 要查找的 IP 地址或 CIDR 字符串（如 "192.168.1.1" 或 "192.168.1.0/24"）
// searchList: 要搜索的列表名称列表（可选，为空则搜索所有列表）
// 返回值：包含该 IP/CIDR 的列表名称切片、是否找到、错误信息
//
// 内部逻辑：
// 1. 检查输入是否包含 "/" 来判断是 CIDR 还是 IP 地址
// 2. 如果是 CIDR：
//    - 解析 CIDR 字符串为前缀
//    - 获取前缀中的地址并取消映射（Unmap）
//    - 判断是 IPv4 还是 IPv6，调用内部 lookup 方法查找前缀
// 3. 如果是 IP 地址：
//    - 解析 IP 地址字符串
//    - 取消映射（Unmap）并判断是 IPv4 还是 IPv6
//    - 调用内部 lookup 方法查找地址
func (c *container) Lookup(ipOrCidr string, searchList ...string) ([]string, bool, error) {
	switch strings.Contains(ipOrCidr, "/") {
	case true: // 包含 "/"，是 CIDR 格式
		// 解析 CIDR 字符串为前缀
		prefix, err := netip.ParsePrefix(ipOrCidr)
		if err != nil {
			return nil, false, err
		}
		// 获取前缀中的地址并取消映射（将 IPv4-mapped IPv6 地址转换为 IPv4）
		addr := prefix.Addr().Unmap()
		switch {
		case addr.Is4():
			// IPv4 前缀，调用内部方法查找
			return c.lookup(prefix, IPv4, searchList...)
		case addr.Is6():
			// IPv6 前缀，调用内部方法查找
			return c.lookup(prefix, IPv6, searchList...)
		}

	case false: // 不包含 "/"，是 IP 地址格式
		// 解析 IP 地址字符串
		addr, err := netip.ParseAddr(ipOrCidr)
		if err != nil {
			return nil, false, err
		}
		// 取消映射（将 IPv4-mapped IPv6 地址转换为 IPv4）
		addr = addr.Unmap()
		switch {
		case addr.Is4():
			// IPv4 地址，调用内部方法查找
			return c.lookup(addr, IPv4, searchList...)
		case addr.Is6():
			// IPv6 地址，调用内部方法查找
			return c.lookup(addr, IPv6, searchList...)
		}
	}

	return nil, false, nil
}

// lookup 内部查找方法，执行实际的查找操作
// addrOrPrefix: IP 地址或前缀（netip.Addr 或 netip.Prefix）
// iptype: IP 类型（IPv4 或 IPv6）
// searchList: 要搜索的列表名称列表（为空则搜索所有列表）
// 返回值：包含该 IP/前缀 的列表名称切片、是否找到、错误信息
//
// 内部逻辑：
// 1. 构建搜索映射表：将搜索列表转换为 map 以便快速查找
//    - 遍历搜索列表，将每个名称转换为大写并去除空格
//    - 将非空名称添加到映射表中
// 2. 初始化结果变量：是否找到标志和结果列表（预分配容量为 8）
// 3. 遍历容器中的所有条目：
//    - 如果指定了搜索列表且当前条目不在列表中，则跳过
//    - 根据 IP 类型获取条目的 IPv4 或 IPv6 地址集合
//    - 如果地址集合为空或获取失败，跳过该条目
// 4. 根据输入类型进行匹配：
//    - 如果是前缀（netip.Prefix）：检查地址集合是否包含该前缀
//    - 如果是地址（netip.Addr）：检查地址集合是否包含该地址
//    - 如果匹配，将该条目名称添加到结果列表中
// 5. 返回结果列表、是否找到标志和错误信息
func (c *container) lookup(addrOrPrefix any, iptype IPType, searchList ...string) ([]string, bool, error) {
	// 构建搜索映射表，用于快速判断条目是否在搜索列表中
	searchMap := make(map[string]bool)
	for _, name := range searchList {
		// 转换为大写并去除空格
		if name = strings.ToUpper(strings.TrimSpace(name)); name != "" {
			searchMap[name] = true
		}
	}

	// 初始化结果变量
	isfound := false
	result := make([]string, 0, 8) // 预分配容量为 8

	// 遍历容器中的所有条目
	for entry := range c.Loop() {
		// 如果指定了搜索列表且当前条目不在列表中，则跳过
		if len(searchMap) > 0 && !searchMap[entry.GetName()] {
			continue
		}

		// 根据 IP 类型获取条目的地址集合
		var ipset *netipx.IPSet
		var err error
		switch iptype {
		case IPv4:
			ipset, err = entry.GetIPv4Set()
		case IPv6:
			ipset, err = entry.GetIPv6Set()
		}

		// 如果获取地址集合失败，返回错误
		if err != nil {
			return nil, false, err
		}

		// 根据输入类型进行匹配
		switch addrOrPrefix := addrOrPrefix.(type) {
		case netip.Prefix:
			// 如果是前缀，检查地址集合是否包含该前缀
			if found := ipset.ContainsPrefix(addrOrPrefix); found {
				isfound = true
				result = append(result, entry.GetName())
			}
		case netip.Addr:
			// 如果是地址，检查地址集合是否包含该地址
			if found := ipset.Contains(addrOrPrefix); found {
				isfound = true
				result = append(result, entry.GetName())
			}
		}
	}

	// 返回结果列表、是否找到标志和错误信息
	return result, isfound, nil
}
