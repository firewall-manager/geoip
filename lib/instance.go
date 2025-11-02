// instance.go 实例管理
// 管理输入和输出转换器，协调数据转换流程
package lib

import (
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/tailscale/hujson"
)

// Instance 实例接口
// 定义了 geoip 转换实例的核心方法
type Instance interface {
	// InitConfig 从配置文件初始化实例
	InitConfig(configFile string) error
	// InitConfigFromBytes 从字节数组初始化实例
	InitConfigFromBytes(content []byte) error
	// AddInput 添加输入转换器
	AddInput(InputConverter)
	// AddOutput 添加输出转换器
	AddOutput(OutputConverter)
	// ResetInput 重置输入转换器列表
	ResetInput()
	// ResetOutput 重置输出转换器列表
	ResetOutput()
	// RunInput 仅运行输入处理
	RunInput(Container) error
	// RunOutput 仅运行输出处理
	RunOutput(Container) error
	// Run 运行完整的转换流程（输入+输出）
	Run() error
}

// instance 实例实现
type instance struct {
	input  []InputConverter  // 输入转换器列表
	output []OutputConverter // 输出转换器列表
}

// NewInstance 创建新的实例
func NewInstance() (Instance, error) {
	return &instance{
		input:  make([]InputConverter, 0),
		output: make([]OutputConverter, 0),
	}, nil
}

// InitConfig 从配置文件初始化实例
// 支持本地文件路径和远程 HTTP(S) URL
//
// 内部逻辑：
// 1. 去除配置文件路径的首尾空格
// 2. 检查路径是否以 "http://" 或 "https://" 开头
//    - 如果是远程 URL，使用 GetRemoteURLContent 下载文件内容
//    - 如果是本地路径，使用 os.ReadFile 读取文件内容
// 3. 如果读取失败，返回错误
// 4. 调用 InitConfigFromBytes 解析配置内容
func (i *instance) InitConfig(configFile string) error {
	var content []byte
	var err error
	// 去除路径首尾空格
	configFile = strings.TrimSpace(configFile)
	// 检查是否为远程 URL（不区分大小写）
	if strings.HasPrefix(strings.ToLower(configFile), "http://") || strings.HasPrefix(strings.ToLower(configFile), "https://") {
		// 从远程 URL 获取配置内容
		content, err = GetRemoteURLContent(configFile)
	} else {
		// 读取本地配置文件
		content, err = os.ReadFile(configFile)
	}
	if err != nil {
		return err
	}

	// 调用 InitConfigFromBytes 解析配置内容
	return i.InitConfigFromBytes(content)
}

// InitConfigFromBytes 从字节数组初始化实例
// 支持带注释和尾随逗号的 JSON（使用 hujson 标准化）
//
// 内部逻辑：
// 1. 创建新的配置结构体
// 2. 使用 hujson.Standardize 将带注释和尾随逗号的 JSON 标准化为标准 JSON
//    - 这会移除注释和尾随逗号，使 JSON 可以被标准库解析
// 3. 使用 json.Unmarshal 解析 JSON 配置
//    - 配置解析过程中会触发各转换器的注册和创建
// 4. 遍历配置中的输入转换器，添加到实例的输入列表
// 5. 遍历配置中的输出转换器，添加到实例的输出列表
func (i *instance) InitConfigFromBytes(content []byte) error {
	config := new(config)

	// 使用 hujson 标准化 JSON，移除注释和尾随逗号
	// 这允许配置文件支持类似 JavaScript 的注释语法
	content, _ = hujson.Standardize(content)

	// 解析 JSON 配置到 config 结构体
	// 在解析过程中，会调用各转换器的 UnmarshalJSON 方法创建转换器实例
	if err := json.Unmarshal(content, &config); err != nil {
		return err
	}

	// 遍历配置中的所有输入转换器，添加到实例的输入列表
	for _, input := range config.Input {
		i.input = append(i.input, input.converter)
	}

	// 遍历配置中的所有输出转换器，添加到实例的输出列表
	for _, output := range config.Output {
		i.output = append(i.output, output.converter)
	}

	return nil
}

// AddInput 添加输入转换器
func (i *instance) AddInput(ic InputConverter) {
	i.input = append(i.input, ic)
}

// AddOutput 添加输出转换器
func (i *instance) AddOutput(oc OutputConverter) {
	i.output = append(i.output, oc)
}

// ResetInput 重置输入转换器列表
func (i *instance) ResetInput() {
	i.input = make([]InputConverter, 0)
}

// ResetOutput 重置输出转换器列表
func (i *instance) ResetOutput() {
	i.output = make([]OutputConverter, 0)
}

// RunInput 仅运行输入处理流程
// 按顺序执行所有输入转换器，将数据添加到容器中
//
// 内部逻辑：
// 1. 按顺序遍历所有输入转换器
// 2. 对每个输入转换器调用其 Input 方法
//    - Input 方法会从数据源读取数据并添加到容器中
//    - 返回更新后的容器（可能包含新添加的数据）
// 3. 如果任何输入转换器返回错误，立即停止并返回错误
// 4. 所有输入转换器执行成功后返回 nil
func (i *instance) RunInput(container Container) error {
	var err error
	// 按顺序执行所有输入转换器
	for _, ic := range i.input {
		// 调用输入转换器的 Input 方法处理数据
		// 容器会被更新（可能添加新的条目）
		container, err = ic.Input(container)
		if err != nil {
			// 如果发生错误，立即返回
			return err
		}
	}

	return nil
}

// RunOutput 仅运行输出处理流程
// 按顺序执行所有输出转换器，将容器数据输出
//
// 内部逻辑：
// 1. 按顺序遍历所有输出转换器
// 2. 对每个输出转换器调用其 Output 方法
//    - Output 方法会读取容器中的数据并输出到指定的目标格式
//    - 容器在输出过程中不会被修改
// 3. 如果任何输出转换器返回错误，立即停止并返回错误
// 4. 所有输出转换器执行成功后返回 nil
func (i *instance) RunOutput(container Container) error {
	// 按顺序执行所有输出转换器
	for _, oc := range i.output {
		// 调用输出转换器的 Output 方法输出数据
		// 容器内容不会被修改，只是读取并输出
		if err := oc.Output(container); err != nil {
			// 如果发生错误，立即返回
			return err
		}
	}

	return nil
}

// Run 运行完整的转换流程
// 先执行输入处理，再执行输出处理
//
// 内部逻辑：
// 1. 验证实例是否配置了至少一个输入转换器和一个输出转换器
//    - 如果没有输入转换器或没有输出转换器，返回错误
// 2. 创建一个新的空容器用于存储数据
// 3. 执行输入处理流程（RunInput）
//    - 所有输入转换器会依次执行，将数据添加到容器中
// 4. 如果输入处理失败，返回错误
// 5. 执行输出处理流程（RunOutput）
//    - 所有输出转换器会依次执行，将容器中的数据输出
// 6. 如果输出处理失败，返回错误
// 7. 所有步骤成功完成，返回 nil
func (i *instance) Run() error {
	// 验证至少有一个输入和一个输出转换器
	if len(i.input) == 0 || len(i.output) == 0 {
		return errors.New("input type and output type must be specified")
	}

	// 创建新的空容器，用于存储从输入转换器读取的数据
	container := NewContainer()

	// 执行输入处理流程：读取数据并填充容器
	if err := i.RunInput(container); err != nil {
		return err
	}

	// 执行输出处理流程：将容器中的数据输出
	if err := i.RunOutput(container); err != nil {
		return err
	}

	return nil
}
