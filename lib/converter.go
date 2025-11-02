// converter.go 转换器注册和管理
// 提供转换器的注册和列表功能
package lib

import (
	"fmt"
	"sort"
	"strings"
)

var (
	// inputConverterMap 输入转换器注册表
	inputConverterMap = make(map[string]InputConverter)
	// outputConverterMap 输出转换器注册表
	outputConverterMap = make(map[string]OutputConverter)
)

// ListInputConverter 列出所有已注册的输入转换器
func ListInputConverter() {
	fmt.Println("All available input formats:")
	keys := make([]string, 0, len(inputConverterMap))
	for name := range inputConverterMap {
		keys = append(keys, name)
	}
	// 按字母顺序排序
	sort.Strings(keys)
	// 输出每个转换器的名称和描述
	for _, name := range keys {
		fmt.Printf("  - %s (%s)\n", name, inputConverterMap[name].GetDescription())
	}
}

// RegisterInputConverter 注册输入转换器
// name: 转换器名称（将被转换为小写）
// c: 转换器实例
func RegisterInputConverter(name string, c InputConverter) error {
	name = strings.TrimSpace(name)
	// 检查是否已注册
	if _, ok := inputConverterMap[name]; ok {
		return ErrDuplicatedConverter
	}
	inputConverterMap[name] = c
	return nil
}

// ListOutputConverter 列出所有已注册的输出转换器
func ListOutputConverter() {
	fmt.Println("All available output formats:")
	keys := make([]string, 0, len(outputConverterMap))
	for name := range outputConverterMap {
		keys = append(keys, name)
	}
	// 按字母顺序排序
	sort.Strings(keys)
	// 输出每个转换器的名称和描述
	for _, name := range keys {
		fmt.Printf("  - %s (%s)\n", name, outputConverterMap[name].GetDescription())
	}
}

// RegisterOutputConverter 注册输出转换器
// name: 转换器名称（将被转换为小写）
// c: 转换器实例
func RegisterOutputConverter(name string, c OutputConverter) error {
	name = strings.TrimSpace(name)
	// 检查是否已注册
	if _, ok := outputConverterMap[name]; ok {
		return ErrDuplicatedConverter
	}
	outputConverterMap[name] = c
	return nil
}
