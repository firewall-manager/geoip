// common.go 通用工具函数
// 提供 HTTP 请求、JSON 解析等通用功能
package lib

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// GetRemoteURLContent 从远程 URL 获取内容并返回字节数组
// 支持 HTTP/HTTPS 协议的远程文件读取
//
// 内部逻辑：
// 1. 使用 http.Get 发起 HTTP GET 请求
// 2. 如果请求失败，返回错误
// 3. 使用 defer 确保响应体被关闭
// 4. 检查 HTTP 状态码，如果不是 200 OK，返回错误
// 5. 使用 io.ReadAll 读取响应体的所有内容
// 6. 返回读取的字节数组
func GetRemoteURLContent(url string) ([]byte, error) {
	// 发起 HTTP GET 请求
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	// 确保响应体被关闭（即使函数提前返回）
	defer resp.Body.Close()

	// 检查 HTTP 状态码是否为 200 OK
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get remote content -> %s: %s", url, resp.Status)
	}

	// 读取响应体的所有内容到字节数组
	return io.ReadAll(resp.Body)
}

// GetRemoteURLReader 从远程 URL 获取内容并返回可读流
// 用于需要流式读取的场景，调用者需要负责关闭响应体
//
// 内部逻辑：
// 1. 使用 http.Get 发起 HTTP GET 请求
// 2. 如果请求失败，返回错误
// 3. 检查 HTTP 状态码，如果不是 200 OK：
//    - 关闭响应体
//    - 返回错误
// 4. 返回响应体（io.ReadCloser），调用者需要负责关闭
// 注意：此函数不自动关闭响应体，调用者必须在使用完毕后调用 Close()
func GetRemoteURLReader(url string) (io.ReadCloser, error) {
	// 发起 HTTP GET 请求
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	// 检查 HTTP 状态码是否为 200 OK
	if resp.StatusCode != http.StatusOK {
		// 如果不是成功状态码，关闭响应体并返回错误
		resp.Body.Close()
		return nil, fmt.Errorf("failed to get remote content -> %s: %s", url, resp.Status)
	}

	// 返回响应体，调用者需要负责关闭
	return resp.Body, nil
}

// WantedListExtended 扩展的期望列表结构
// 支持两种格式：字符串切片或字符串到字符串切片的映射
type WantedListExtended struct {
	TypeSlice []string            // 字符串切片格式
	TypeMap   map[string][]string // 映射格式
}

// UnmarshalJSON 自定义 JSON 反序列化
// 支持将 JSON 解析为字符串切片或映射两种格式
//
// 内部逻辑：
// 1. 如果 JSON 数据为空，直接返回 nil（不设置任何字段）
// 2. 准备两个目标变量：字符串切片和字符串到字符串切片的映射
// 3. 首先尝试将 JSON 解析为字符串切片格式（如：["list1", "list2"]）
// 4. 如果解析失败，尝试将 JSON 解析为映射格式（如：{"key1": ["list1"], "key2": ["list2"]}）
// 5. 如果两种格式都解析失败，返回错误
// 6. 将解析结果保存到结构体的对应字段中
//    - 如果解析为切片，TypeSlice 包含数据，TypeMap 为空
//    - 如果解析为映射，TypeMap 包含数据，TypeSlice 为空
func (w *WantedListExtended) UnmarshalJSON(data []byte) error {
	// 如果 JSON 数据为空，直接返回
	if len(data) == 0 {
		return nil
	}

	// 准备解析目标变量
	slice := make([]string, 0)
	mapMap := make(map[string][]string, 0)

	// 首先尝试解析为字符串切片格式
	// 例如：["list1", "list2", "list3"]
	err := json.Unmarshal(data, &slice)
	if err != nil {
		// 如果切片格式解析失败，尝试解析为映射格式
		// 例如：{"group1": ["list1", "list2"], "group2": ["list3"]}
		err2 := json.Unmarshal(data, &mapMap)
		if err2 != nil {
			// 如果两种格式都失败，返回错误
			return err2
		}
	}

	// 保存解析结果到结构体字段
	w.TypeSlice = slice
	w.TypeMap = mapMap

	return nil
}
