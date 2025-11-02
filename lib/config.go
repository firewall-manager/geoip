// config.go 配置文件解析
// 处理 JSON 格式的配置文件，支持从配置文件创建输入和输出转换器
package lib

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

var (
	// inputConfigCreatorCache 输入转换器配置创建器缓存
	inputConfigCreatorCache = make(map[string]inputConfigCreator)
	// outputConfigCreatorCache 输出转换器配置创建器缓存
	outputConfigCreatorCache = make(map[string]outputConfigCreator)
)

// inputConfigCreator 输入转换器配置创建器函数类型
type inputConfigCreator func(Action, json.RawMessage) (InputConverter, error)

// outputConfigCreator 输出转换器配置创建器函数类型
type outputConfigCreator func(Action, json.RawMessage) (OutputConverter, error)

// RegisterInputConfigCreator 注册输入转换器配置创建器
// id: 转换器类型标识符
// fn: 创建器函数
func RegisterInputConfigCreator(id string, fn inputConfigCreator) error {
	id = strings.ToLower(id)
	if _, found := inputConfigCreatorCache[id]; found {
		return errors.New("config creator has already been registered")
	}
	inputConfigCreatorCache[id] = fn
	return nil
}

// createInputConfig 根据配置创建输入转换器
func createInputConfig(id string, action Action, data json.RawMessage) (InputConverter, error) {
	id = strings.ToLower(id)
	fn, found := inputConfigCreatorCache[id]
	if !found {
		return nil, errors.New("unknown config type")
	}
	return fn(action, data)
}

// RegisterOutputConfigCreator 注册输出转换器配置创建器
// id: 转换器类型标识符
// fn: 创建器函数
func RegisterOutputConfigCreator(id string, fn outputConfigCreator) error {
	id = strings.ToLower(id)
	if _, found := outputConfigCreatorCache[id]; found {
		return errors.New("config creator has already been registered")
	}
	outputConfigCreatorCache[id] = fn
	return nil
}

// createOutputConfig 根据配置创建输出转换器
func createOutputConfig(id string, action Action, data json.RawMessage) (OutputConverter, error) {
	id = strings.ToLower(id)
	fn, found := outputConfigCreatorCache[id]
	if !found {
		return nil, errors.New("unknown config type")
	}
	return fn(action, data)
}

// config 配置文件结构
type config struct {
	Input  []*inputConvConfig  `json:"input"`  // 输入转换器配置列表
	Output []*outputConvConfig `json:"output"` // 输出转换器配置列表
}

// inputConvConfig 输入转换器配置
type inputConvConfig struct {
	iType     string          // 类型名称
	action    Action          // 操作类型
	converter InputConverter  // 转换器实例
}

// UnmarshalJSON 自定义 JSON 反序列化，从配置创建输入转换器
//
// 内部逻辑：
// 1. 定义临时结构体用于解析 JSON 的 type、action 和 args 字段
// 2. 使用 json.Unmarshal 解析 JSON 数据
// 3. 验证操作类型（action）是否在注册表中有效
//    - 输入转换器支持的操作：add、remove
// 4. 调用 createInputConfig 创建输入转换器实例
//    - 根据转换器类型（type）查找已注册的创建器函数
//    - 使用 action 和 args 调用创建器函数创建转换器
// 5. 保存转换器的类型、操作和实例到配置结构体中
func (i *inputConvConfig) UnmarshalJSON(data []byte) error {
	// 定义临时结构体用于解析 JSON
	var temp struct {
		Type   string          `json:"type"`   // 转换器类型（如 "maxmindMMDB", "text" 等）
		Action Action          `json:"action"` // 操作类型（"add" 或 "remove"）
		Args   json.RawMessage `json:"args"`   // 转换器特定参数（原始 JSON，由转换器自行解析）
	}

	// 解析 JSON 数据到临时结构体
	if err := json.Unmarshal(data, &temp); err != nil {
		return err
	}

	// 验证操作类型是否在注册表中有效
	// 输入转换器支持的操作：add（添加数据）、remove（移除数据）
	if !ActionsRegistry[temp.Action] {
		return fmt.Errorf("invalid action %s in type %s", temp.Action, temp.Type)
	}

	// 根据类型、操作和参数创建输入转换器实例
	// 这会调用相应转换器类型的创建器函数
	config, err := createInputConfig(temp.Type, temp.Action, temp.Args)
	if err != nil {
		return err
	}

	// 保存转换器的信息到配置结构体中
	i.iType = config.GetType()
	i.action = config.GetAction()
	i.converter = config

	return nil
}

// outputConvConfig 输出转换器配置
type outputConvConfig struct {
	iType     string           // 类型名称
	action    Action           // 操作类型
	converter OutputConverter  // 转换器实例
}

// UnmarshalJSON 自定义 JSON 反序列化，从配置创建输出转换器
//
// 内部逻辑：
// 1. 定义临时结构体用于解析 JSON 的 type、action 和 args 字段
// 2. 使用 json.Unmarshal 解析 JSON 数据
// 3. 如果操作类型（action）为空，默认为 "output"
//    - 输出转换器默认操作是输出数据
// 4. 验证操作类型是否在注册表中有效
//    - 输出转换器支持的操作：output（输出数据）
// 5. 调用 createOutputConfig 创建输出转换器实例
//    - 根据转换器类型（type）查找已注册的创建器函数
//    - 使用 action 和 args 调用创建器函数创建转换器
// 6. 保存转换器的类型、操作和实例到配置结构体中
func (i *outputConvConfig) UnmarshalJSON(data []byte) error {
	// 定义临时结构体用于解析 JSON
	var temp struct {
		Type   string          `json:"type"`   // 转换器类型（如 "v2rayGeoIPDat", "clashRuleSet" 等）
		Action Action          `json:"action"` // 操作类型（可选，默认为 "output"）
		Args   json.RawMessage `json:"args"`   // 转换器特定参数（原始 JSON，由转换器自行解析）
	}

	// 解析 JSON 数据到临时结构体
	if err := json.Unmarshal(data, &temp); err != nil {
		return err
	}

	// 如果未指定操作类型，默认为输出操作
	// 输出转换器的主要作用就是输出数据，所以默认为 output
	if temp.Action == "" {
		temp.Action = ActionOutput
	}

	// 验证操作类型是否在注册表中有效
	// 输出转换器支持的操作：output（输出数据）
	if !ActionsRegistry[temp.Action] {
		return fmt.Errorf("invalid action %s in type %s", temp.Action, temp.Type)
	}

	// 根据类型、操作和参数创建输出转换器实例
	// 这会调用相应转换器类型的创建器函数
	config, err := createOutputConfig(temp.Type, temp.Action, temp.Args)
	if err != nil {
		return err
	}

	// 保存转换器的信息到配置结构体中
	i.iType = config.GetType()
	i.action = config.GetAction()
	i.converter = config

	return nil
}
