// text_in.go 纯文本输入插件
// 从纯文本文件、目录、远程 URL 或直接提供的 IP/CIDR 列表读取数据
package plaintext

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// TypeTextIn 插件类型标识符
	TypeTextIn = "text"
	// DescTextIn 插件描述
	DescTextIn = "Convert plaintext IP & CIDR to other formats"
)

func init() {
	// 注册输入转换器配置创建器
	lib.RegisterInputConfigCreator(TypeTextIn, func(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
		return newTextIn(TypeTextIn, DescTextIn, action, data)
	})
	// 注册输入转换器
	lib.RegisterInputConverter(TypeTextIn, &TextIn{
		Description: DescTextIn,
	})
}

// newTextIn 创建纯文本输入转换器
// iType: 转换器类型
// iDesc: 转换器描述
// action: 操作类型（add 或 remove）
// data: JSON 配置数据，包含：
//   - name: 条目名称（当使用 URI 或 IPOrCIDR 时必需）
//   - uri: 文件 URI（本地路径或远程 URL）
//   - ipOrCIDR: 直接提供的 IP/CIDR 列表（仅 TypeTextIn 支持）
//   - inputDir: 输入目录路径（与 name/uri/ipOrCIDR 互斥）
//   - wantedList: 要处理的列表名称（可选）
//   - onlyIPType: 仅处理的 IP 类型（可选）
//   - jsonPath: JSON 路径（仅 TypeJSONIn 需要）
//   - removePrefixesInLine: 要从行首移除的前缀列表（可选）
//   - removeSuffixesInLine: 要从行尾移除的后缀列表（可选）
//
// 内部逻辑：
// 1. 验证类型不为空
// 2. 解析 JSON 配置数据
// 3. 验证配置参数的组合有效性：
//    - 如果指定了 inputDir，不能同时使用 name、uri 或 ipOrCIDR
//    - 如果没有指定 inputDir，必须提供 name，并且必须提供 uri 或 ipOrCIDR 之一
//    - 只有 TypeTextIn 支持 ipOrCIDR 参数
//    - TypeJSONIn 必须提供 jsonPath
// 4. 构建想要的列表映射表（用于过滤）
// 5. 创建并返回转换器实例
func newTextIn(iType string, iDesc string, action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
	var tmp struct {
		Name       string     `json:"name"`       // 条目名称
		URI        string     `json:"uri"`        // 文件 URI（本地路径或远程 URL）
		IPOrCIDR   []string   `json:"ipOrCIDR"`   // 直接提供的 IP/CIDR 列表
		InputDir   string     `json:"inputDir"`   // 输入目录路径
		Want       []string   `json:"wantedList"` // 要处理的列表名称
		OnlyIPType lib.IPType `json:"onlyIPType"` // 仅处理的 IP 类型

		JSONPath             []string `json:"jsonPath"`             // JSON 路径（用于 JSON 输入）
		RemovePrefixesInLine []string `json:"removePrefixesInLine"` // 要从行首移除的前缀
		RemoveSuffixesInLine []string `json:"removeSuffixesInLine"` // 要从行尾移除的后缀
	}

	// 验证类型不为空
	if strings.TrimSpace(iType) == "" {
		return nil, fmt.Errorf("type is required")
	}

	// 解析 JSON 配置数据
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tmp); err != nil {
			return nil, err
		}
	}

	// 验证：只有 TypeTextIn 支持 ipOrCIDR 参数
	if iType != TypeTextIn && len(tmp.IPOrCIDR) > 0 {
		return nil, fmt.Errorf("❌ [type %s | action %s] ipOrCIDR is invalid for this input format", iType, action)
	}

	// 验证：TypeJSONIn 必须提供 jsonPath
	if iType == TypeJSONIn && len(tmp.JSONPath) == 0 {
		return nil, fmt.Errorf("❌ [type %s | action %s] missing jsonPath", iType, action)
	}

	// 验证配置参数的组合有效性
	if tmp.InputDir == "" {
		// 如果没有指定 inputDir，必须提供 name
		if tmp.Name == "" {
			return nil, fmt.Errorf("❌ [type %s | action %s] missing inputDir or name", iType, action)
		}
		// 必须提供 uri 或 ipOrCIDR 之一
		if tmp.URI == "" && len(tmp.IPOrCIDR) == 0 {
			return nil, fmt.Errorf("❌ [type %s | action %s] missing uri or ipOrCIDR", iType, action)
		}
	} else if tmp.Name != "" || tmp.URI != "" || len(tmp.IPOrCIDR) > 0 {
		// 如果指定了 inputDir，不能同时使用 name、uri 或 ipOrCIDR
		return nil, fmt.Errorf("❌ [type %s | action %s] inputDir is not allowed to be used with name or uri or ipOrCIDR", iType, action)
	}

	// 过滤和构建想要的列表映射表
	wantList := make(map[string]bool)
	for _, want := range tmp.Want {
		// 转换为大写并去除空格
		if want = strings.ToUpper(strings.TrimSpace(want)); want != "" {
			wantList[want] = true
		}
	}

	return &TextIn{
		Type:        iType,
		Action:      action,
		Description: iDesc,
		Name:        tmp.Name,
		URI:         tmp.URI,
		IPOrCIDR:    tmp.IPOrCIDR,
		InputDir:    tmp.InputDir,
		Want:        wantList,
		OnlyIPType:  tmp.OnlyIPType,

		JSONPath:             tmp.JSONPath,
		RemovePrefixesInLine: tmp.RemovePrefixesInLine,
		RemoveSuffixesInLine: tmp.RemoveSuffixesInLine,
	}, nil
}

func (t *TextIn) GetType() string {
	return t.Type
}

func (t *TextIn) GetAction() lib.Action {
	return t.Action
}

func (t *TextIn) GetDescription() string {
	return t.Description
}

// Input 从数据源读取 IP/CIDR 并添加到容器中
//
// 内部逻辑：
// 1. 根据配置的数据源类型选择相应的读取方式：
//    - 如果指定了 InputDir：遍历目录中的所有文件
//    - 如果指定了 Name 和 URI：根据 URI 类型选择远程或本地文件
//    - 如果指定了 Name 和 IPOrCIDR：直接使用提供的 IP/CIDR 列表
// 2. 将所有读取的数据组织成条目（Entry）映射表
// 3. 根据 OnlyIPType 配置确定要忽略的 IP 类型
// 4. 验证是否至少生成了一个条目
// 5. 根据操作类型将条目添加到容器或从容器中移除：
//    - ActionAdd: 添加到容器
//    - ActionRemove: 从容器中移除前缀
func (t *TextIn) Input(container lib.Container) (lib.Container, error) {
	// 创建条目映射表，键为条目名称
	entries := make(map[string]*lib.Entry)
	var err error

	// 根据配置选择数据源和处理方式
	switch {
	case t.InputDir != "":
		// 情况 1: 指定了输入目录，遍历目录中的所有文件
		err = t.walkDir(t.InputDir, entries)

	case t.Name != "" && t.URI != "":
		// 情况 2: 指定了名称和 URI
		switch {
		case strings.HasPrefix(strings.ToLower(t.URI), "http://"), strings.HasPrefix(strings.ToLower(t.URI), "https://"):
			// 远程 URL，从远程文件读取
			err = t.walkRemoteFile(t.URI, t.Name, entries)
		default:
			// 本地路径，从本地文件读取
			err = t.walkLocalFile(t.URI, t.Name, entries)
		}
		if err != nil {
			return nil, err
		}

		// 使用 fallthrough 继续处理 IPOrCIDR（如果存在）
		fallthrough

	case t.Name != "" && len(t.IPOrCIDR) > 0:
		// 情况 3: 指定了名称和 IP/CIDR 列表，直接添加
		err = t.appendIPOrCIDR(t.IPOrCIDR, t.Name, entries)

	default:
		// 无效的配置组合
		return nil, fmt.Errorf("❌ [type %s | action %s] config missing argument inputDir or name or uri or ipOrCIDR", t.Type, t.Action)
	}

	if err != nil {
		return nil, err
	}

	// 根据 OnlyIPType 配置确定要忽略的 IP 类型
	var ignoreIPType lib.IgnoreIPOption
	switch t.OnlyIPType {
	case lib.IPv4:
		// 如果只处理 IPv4，忽略 IPv6
		ignoreIPType = lib.IgnoreIPv6
	case lib.IPv6:
		// 如果只处理 IPv6，忽略 IPv4
		ignoreIPType = lib.IgnoreIPv4
	}

	// 验证是否至少生成了一个条目
	if len(entries) == 0 {
		return nil, fmt.Errorf("❌ [type %s | action %s] no entry is generated", t.Type, t.Action)
	}

	// 遍历所有生成的条目，根据操作类型执行相应操作
	for _, entry := range entries {
		switch t.Action {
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
	}

	return container, nil
}

// walkDir 遍历目录中的所有文件并处理
//
// 内部逻辑：
// 1. 使用 filepath.Walk 递归遍历目录
// 2. 跳过目录，只处理文件
// 3. 对每个文件调用 walkLocalFile 处理
//    - 文件名的基名（去除路径和扩展名）将作为条目名称
func (t *TextIn) walkDir(dir string, entries map[string]*lib.Entry) error {
	// 递归遍历目录
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		// 如果访问文件出错，返回错误
		if err != nil {
			return err
		}
		// 如果是目录，跳过
		if info.IsDir() {
			return nil
		}

		// 处理文件（传入空字符串作为 name，会使用文件名作为条目名称）
		if err := t.walkLocalFile(path, "", entries); err != nil {
			return err
		}

		return nil
	})

	return err
}

// walkLocalFile 处理本地文件并读取 IP/CIDR
//
// 内部逻辑：
// 1. 确定条目名称：
//    - 如果提供了 name 参数，使用该名称
//    - 如果没有提供，使用文件名的基名（去除扩展名）
//      * 验证文件名是否符合命名规范（只能包含字母、数字、下划线、点和连字符）
//      * 去除文件扩展名（但保留隐藏文件的前导点）
// 2. 将条目名称转换为大写
// 3. 如果指定了想要的列表（Want），检查该条目是否在列表中，如果不在则跳过
// 4. 检查条目名称是否已存在，如果存在则返回重复错误
// 5. 创建新条目并打开文件
// 6. 调用 scanFile 扫描文件内容并添加到条目中
// 7. 将条目添加到条目映射表中
func (t *TextIn) walkLocalFile(path, name string, entries map[string]*lib.Entry) error {
	entryName := ""
	name = strings.TrimSpace(name)
	if name != "" {
		// 如果提供了名称，直接使用
		entryName = name
	} else {
		// 如果没有提供名称，从文件名生成
		entryName = filepath.Base(path)

		// 检查文件名是否符合命名规范（只能包含字母、数字、下划线、点和连字符）
		if !regexp.MustCompile(`^[a-zA-Z0-9_.\-]+$`).MatchString(entryName) {
			return fmt.Errorf("❌ [type %s | action %s] filename %s cannot be entry name, please remove special characters in it", t.Type, t.Action, entryName)
		}

		// 去除文件扩展名，但保留隐藏文件的前导点（文件名以 "." 开头）
		dotIndex := strings.LastIndex(entryName, ".")
		if dotIndex > 0 {
			entryName = entryName[:dotIndex]
		}
	}

	// 将条目名称转换为大写（统一格式）
	entryName = strings.ToUpper(entryName)

	// 如果指定了想要的列表，检查当前条目是否在列表中
	if len(t.Want) > 0 && !t.Want[entryName] {
		return nil
	}
	// 检查是否已存在同名条目（避免重复）
	if _, found := entries[entryName]; found {
		return fmt.Errorf("❌ [type %s | action %s] found duplicated list %s", t.Type, t.Action, entryName)
	}

	// 创建新条目
	entry := lib.NewEntry(entryName)
	// 打开文件
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	// 扫描文件内容并添加到条目中
	if err := t.scanFile(file, entry); err != nil {
		return err
	}

	// 将条目添加到映射表中
	entries[entryName] = entry

	return nil
}

// walkRemoteFile 处理远程文件并读取 IP/CIDR
//
// 内部逻辑：
// 1. 使用 http.Get 从远程 URL 获取文件内容
// 2. 检查 HTTP 状态码是否为 200（成功）
// 3. 将条目名称转换为大写
// 4. 如果指定了想要的列表（Want），检查该条目是否在列表中，如果不在则跳过
// 5. 创建新条目
// 6. 调用 scanFile 扫描响应体内容并添加到条目中
// 7. 将条目添加到条目映射表中
func (t *TextIn) walkRemoteFile(url, name string, entries map[string]*lib.Entry) error {
	// 从远程 URL 获取文件
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 检查 HTTP 状态码
	if resp.StatusCode != 200 {
		return fmt.Errorf("❌ [type %s | action %s] failed to get remote file %s, http status code %d", t.Type, t.Action, url, resp.StatusCode)
	}

	// 将条目名称转换为大写（统一格式）
	name = strings.ToUpper(name)

	// 如果指定了想要的列表，检查当前条目是否在列表中
	if len(t.Want) > 0 && !t.Want[name] {
		return nil
	}

	// 创建新条目
	entry := lib.NewEntry(name)
	// 扫描响应体内容并添加到条目中
	if err := t.scanFile(resp.Body, entry); err != nil {
		return err
	}

	// 将条目添加到映射表中
	entries[name] = entry

	return nil
}

// appendIPOrCIDR 将直接提供的 IP/CIDR 列表添加到条目中
//
// 内部逻辑：
// 1. 将条目名称转换为大写
// 2. 检查是否已存在同名条目，如果不存在则创建新条目
// 3. 遍历 IP/CIDR 列表，去除空格后添加到条目中
// 4. 将条目添加到条目映射表中
func (t *TextIn) appendIPOrCIDR(ipOrCIDR []string, name string, entries map[string]*lib.Entry) error {
	// 将条目名称转换为大写（统一格式）
	name = strings.ToUpper(name)

	// 检查是否已存在同名条目
	entry, found := entries[name]
	if !found {
		// 如果不存在，创建新条目
		entry = lib.NewEntry(name)
	}

	// 遍历 IP/CIDR 列表
	for _, cidr := range ipOrCIDR {
		// 去除空格并添加到条目中
		if err := entry.AddPrefix(strings.TrimSpace(cidr)); err != nil {
			return err
		}
	}

	// 将条目添加到映射表中
	entries[name] = entry

	return nil
}
