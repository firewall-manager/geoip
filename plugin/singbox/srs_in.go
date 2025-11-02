// srs_in.go sing-box SRS 输入插件
// 从 sing-box SRS（规则集）文件中读取 IP/CIDR 数据
package singbox

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Loyalsoldier/geoip/lib"
	"github.com/sagernet/sing-box/common/srs"
)

const (
	// TypeSRSIn 插件类型标识符
	TypeSRSIn = "singboxSRS"
	// DescSRSIn 插件描述
	DescSRSIn = "Convert sing-box SRS data to other formats"
)

func init() {
	// 注册 sing-box SRS 输入转换器配置创建器
	lib.RegisterInputConfigCreator(TypeSRSIn, func(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
		return newSRSIn(action, data)
	})
	// 注册 sing-box SRS 输入转换器
	lib.RegisterInputConverter(TypeSRSIn, &SRSIn{
		Description: DescSRSIn,
	})
}

// newSRSIn 创建 sing-box SRS 输入转换器
// action: 操作类型（add 或 remove）
// data: JSON 配置数据，包含：
//   - name: 条目名称（当使用 URI 时必需，与 URI 一起使用）
//   - uri: 文件 URI（本地路径或远程 URL，与 name 一起使用）
//   - inputDir: 输入目录路径（与 name/uri 互斥）
//   - wantedList: 要处理的列表名称（可选）
//   - onlyIPType: 仅处理的 IP 类型（可选）
//
// 内部逻辑：
// 1. 解析 JSON 配置数据
// 2. 验证配置参数的组合有效性：
//    - 必须提供 inputDir 或 (name + uri) 之一
//    - name 和 uri 必须同时提供或同时不提供
// 3. 过滤和构建想要的列表映射表（用于过滤）
// 4. 创建并返回转换器实例
func newSRSIn(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
	var tmp struct {
		Name       string     `json:"name"`       // 条目名称
		URI        string     `json:"uri"`        // 文件 URI（本地路径或远程 URL）
		InputDir   string     `json:"inputDir"`   // 输入目录路径
		Want       []string   `json:"wantedList"` // 要处理的列表名称
		OnlyIPType lib.IPType `json:"onlyIPType"` // 仅处理的 IP 类型
	}

	// 解析 JSON 配置数据
	if len(data) > 0 {
		if err := json.Unmarshal(data, &tmp); err != nil {
			return nil, err
		}
	}

	// 验证：必须提供 inputDir 或 (name + uri) 之一
	if tmp.Name == "" && tmp.URI == "" && tmp.InputDir == "" {
		return nil, fmt.Errorf("❌ [type %s | action %s] missing inputdir or name or uri", TypeSRSIn, action)
	}

	// 验证：name 和 uri 必须同时提供或同时不提供
	if (tmp.Name != "" && tmp.URI == "") || (tmp.Name == "" && tmp.URI != "") {
		return nil, fmt.Errorf("❌ [type %s | action %s] name & uri must be specified together", TypeSRSIn, action)
	}

	// 过滤和构建想要的列表映射表
	wantList := make(map[string]bool)
	for _, want := range tmp.Want {
		// 转换为大写并去除空格
		if want = strings.ToUpper(strings.TrimSpace(want)); want != "" {
			wantList[want] = true
		}
	}

	return &SRSIn{
		Type:        TypeSRSIn,
		Action:      action,
		Description: DescSRSIn,
		Name:        tmp.Name,
		URI:         tmp.URI,
		InputDir:    tmp.InputDir,
		Want:        wantList,
		OnlyIPType:  tmp.OnlyIPType,
	}, nil
}

// SRSIn sing-box SRS 输入转换器结构
type SRSIn struct {
	Type        string           // 转换器类型
	Action      lib.Action       // 操作类型
	Description string           // 描述信息
	Name        string           // 条目名称
	URI         string           // 文件 URI（本地路径或远程 URL）
	InputDir    string           // 输入目录
	Want        map[string]bool  // 要处理的列表名称映射表（用于过滤）
	OnlyIPType  lib.IPType       // 仅处理的 IP 类型
}

func (s *SRSIn) GetType() string {
	return s.Type
}

func (s *SRSIn) GetAction() lib.Action {
	return s.Action
}

func (s *SRSIn) GetDescription() string {
	return s.Description
}

// Input 从 SRS 文件中读取 IP/CIDR 并添加到容器中
//
// 内部逻辑：
// 1. 根据配置的数据源类型选择相应的读取方式：
//    - 如果指定了 InputDir：遍历目录中的所有文件
//    - 如果指定了 Name 和 URI：根据 URI 类型选择远程或本地文件
// 2. 调用 generateEntries 从 SRS 文件内容生成条目
// 3. 验证是否至少生成了一个条目
// 4. 根据 OnlyIPType 配置确定要忽略的 IP 类型
// 5. 根据操作类型将条目添加到容器或从容器中移除：
//    - ActionAdd: 添加到容器
//    - ActionRemove: 从容器中移除前缀
func (s *SRSIn) Input(container lib.Container) (lib.Container, error) {
	entries := make(map[string]*lib.Entry)
	var err error

	// 根据配置选择数据源和处理方式
	switch {
	case s.InputDir != "":
		// 情况 1: 指定了输入目录，遍历目录中的所有文件
		err = s.walkDir(s.InputDir, entries)
	case s.Name != "" && s.URI != "":
		// 情况 2: 指定了名称和 URI
		switch {
		case strings.HasPrefix(strings.ToLower(s.URI), "http://"), strings.HasPrefix(strings.ToLower(s.URI), "https://"):
			// 远程 URL，从远程文件读取
			err = s.walkRemoteFile(s.URI, s.Name, entries)
		default:
			// 本地路径，从本地文件读取
			err = s.walkLocalFile(s.URI, s.Name, entries)
		}
	default:
		// 无效的配置组合
		return nil, fmt.Errorf("❌ [type %s | action %s] config missing argument inputDir or name or uri", s.Type, s.Action)
	}

	if err != nil {
		return nil, err
	}

	// 验证是否至少生成了一个条目
	if len(entries) == 0 {
		return nil, fmt.Errorf("❌ [type %s | action %s] no entry is generated", s.Type, s.Action)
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

	// 遍历所有生成的条目，根据操作类型执行相应操作
	for _, entry := range entries {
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
func (s *SRSIn) walkDir(dir string, entries map[string]*lib.Entry) error {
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
		if err := s.walkLocalFile(path, "", entries); err != nil {
			return err
		}

		return nil
	})

	return err
}

// walkLocalFile 处理本地 SRS 文件并读取 IP/CIDR
//
// 内部逻辑：
// 1. 确定条目名称：
//    - 如果提供了 name 参数，使用该名称
//    - 如果没有提供，使用文件名的基名（去除扩展名）
//      * 验证文件名是否符合命名规范（只能包含字母、数字、下划线、点和连字符）
//      * 去除文件扩展名（但保留隐藏文件的前导点）
// 2. 将条目名称转换为大写
// 3. 检查条目名称是否已存在，如果存在则返回重复错误
// 4. 打开文件并调用 generateEntries 解析 SRS 格式并添加到条目中
func (s *SRSIn) walkLocalFile(path, name string, entries map[string]*lib.Entry) error {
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
			return fmt.Errorf("❌ [type %s | action %s] filename %s cannot be entry name, please remove special characters in it", s.Type, s.Action, entryName)
		}

		// 去除文件扩展名，但保留隐藏文件的前导点（文件名以 "." 开头）
		dotIndex := strings.LastIndex(entryName, ".")
		if dotIndex > 0 {
			entryName = entryName[:dotIndex]
		}
	}

	// 将条目名称转换为大写（统一格式）
	entryName = strings.ToUpper(entryName)
	// 检查是否已存在同名条目（避免重复）
	if _, found := entries[entryName]; found {
		return fmt.Errorf("❌ [type %s | action %s] found duplicated list %s", s.Type, s.Action, entryName)
	}

	// 打开文件
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// 解析 SRS 格式并添加到条目中
	if err := s.generateEntries(entryName, file, entries); err != nil {
		return err
	}

	return nil
}

// walkRemoteFile 处理远程 SRS 文件并读取 IP/CIDR
//
// 内部逻辑：
// 1. 使用 http.Get 从远程 URL 获取文件内容
// 2. 检查 HTTP 状态码是否为 200（成功）
// 3. 调用 generateEntries 解析响应体内容（SRS 格式）并添加到条目中
func (s *SRSIn) walkRemoteFile(url, name string, entries map[string]*lib.Entry) error {
	// 从远程 URL 获取文件
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 检查 HTTP 状态码
	if resp.StatusCode != 200 {
		return fmt.Errorf("❌ [type %s | action %s] failed to get remote file %s, http status code %d", s.Type, s.Action, url, resp.StatusCode)
	}

	// 解析响应体内容（SRS 格式）并添加到条目中
	if err := s.generateEntries(name, resp.Body, entries); err != nil {
		return err
	}

	return nil
}

// generateEntries 从 SRS 文件内容生成条目
//
// 内部逻辑：
// 1. 将条目名称转换为大写
// 2. 如果指定了想要的列表（Want），检查该条目是否在列表中，如果不在则返回（跳过）
// 3. 获取或创建对应名称的条目
// 4. 使用 srs.Read 读取并解析 SRS 格式文件
// 5. 遍历规则集中的所有规则，提取每个规则的 IPCIDR 列表
// 6. 将每个 CIDR 添加到条目中
// 7. 将条目添加到条目映射表中
func (s *SRSIn) generateEntries(name string, reader io.Reader, entries map[string]*lib.Entry) error {
	// 将条目名称转换为大写（统一格式）
	name = strings.ToUpper(name)

	// 如果指定了想要的列表，检查当前条目是否在列表中
	if len(s.Want) > 0 && !s.Want[name] {
		return nil
	}

	// 获取或创建对应名称的条目
	entry, found := entries[name]
	if !found {
		entry = lib.NewEntry(name)
	}

	// 使用 srs.Read 读取并解析 SRS 格式文件
	plainRuleSet, err := srs.Read(reader, true)
	if err != nil {
		return err
	}

	// 遍历规则集中的所有规则，提取 IPCIDR 列表
	for _, rule := range plainRuleSet.Options.Rules {
		// 遍历每个规则的 IPCIDR 列表
		for _, cidrStr := range rule.DefaultOptions.IPCIDR {
			// 将 CIDR 添加到条目中
			if err := entry.AddPrefix(cidrStr); err != nil {
				return err
			}
		}
	}

	// 将条目添加到映射表中
	entries[name] = entry
	return nil
}
