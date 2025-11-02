// text_out.go 纯文本输出插件
// 将容器中的数据转换为纯文本 CIDR 格式并输出到文件
package plaintext

import (
	"encoding/json"
	"log"
	"slices"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// TypeTextOut 纯文本输出插件类型标识符
	TypeTextOut = "text"
	// DescTextOut 纯文本输出插件描述
	DescTextOut = "Convert data to plaintext CIDR format"
)

func init() {
	// 注册纯文本输出转换器配置创建器
	// 该插件扩展了 TextOut 类型，通过调用 newTextOut 创建转换器实例
	// 实际的文件序列化逻辑在 common_out.go 的 marshalBytesForTextOut 方法中实现
	lib.RegisterOutputConfigCreator(TypeTextOut, func(action lib.Action, data json.RawMessage) (lib.OutputConverter, error) {
		return newTextOut(TypeTextOut, DescTextOut, action, data)
	})
	// 注册纯文本输出转换器
	lib.RegisterOutputConverter(TypeTextOut, &TextOut{
		Description: DescTextOut,
	})
}

func (t *TextOut) GetType() string {
	return t.Type
}

func (t *TextOut) GetAction() lib.Action {
	return t.Action
}

func (t *TextOut) GetDescription() string {
	return t.Description
}

// Output 将容器中的数据输出到文件
//
// 内部逻辑：
// 1. 调用 filterAndSortList 获取要输出的列表名称（已过滤和排序）
// 2. 遍历每个列表名称：
//    - 从容器中获取对应的条目
//    - 如果条目不存在，记录警告并跳过
//    - 调用 marshalBytes 将条目序列化为字节数组
//    - 生成文件名（条目名称小写 + 扩展名）
//    - 调用 writeFile 将数据写入文件
// 该方法在 text_out.go 中实现，具体的序列化逻辑在 common_out.go 中
func (t *TextOut) Output(container lib.Container) error {
	// 获取要输出的列表名称（已过滤和排序）
	for _, name := range t.filterAndSortList(container) {
		// 从容器中获取条目
		entry, found := container.GetEntry(name)
		if !found {
			// 如果条目不存在，记录警告并跳过
			log.Printf("❌ entry %s not found\n", name)
			continue
		}

		// 将条目序列化为字节数组
		data, err := t.marshalBytes(entry)
		if err != nil {
			return err
		}

		// 生成文件名（条目名称转换为小写 + 扩展名）
		filename := strings.ToLower(entry.GetName()) + t.OutputExt
		// 将数据写入文件
		if err := t.writeFile(filename, data); err != nil {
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
// 该方法在 text_out.go 中实现，与 common_out.go 中的实现相同
func (t *TextOut) filterAndSortList(container lib.Container) []string {
	// 构建排除映射表，用于快速判断列表是否应被排除
	excludeMap := make(map[string]bool)
	for _, exclude := range t.Exclude {
		// 转换为大写并去除空格
		if exclude = strings.ToUpper(strings.TrimSpace(exclude)); exclude != "" {
			excludeMap[exclude] = true
		}
	}

	// 如果指定了想要的列表，使用该列表
	wantList := make([]string, 0, len(t.Want))
	for _, want := range t.Want {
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
