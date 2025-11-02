// lib.go 核心库定义
// 定义了输入/输出转换器的接口、操作类型、IP 类型等核心类型和常量
package lib

const (
	// ActionAdd 添加操作：向容器中添加条目
	ActionAdd Action = "add"
	// ActionRemove 删除操作：从容器中删除条目
	ActionRemove Action = "remove"
	// ActionOutput 输出操作：将容器内容输出
	ActionOutput Action = "output"

	// IPv4 IPv4 地址类型
	IPv4 IPType = "ipv4"
	// IPv6 IPv6 地址类型
	IPv6 IPType = "ipv6"

	// CaseRemovePrefix 删除模式：删除前缀
	CaseRemovePrefix CaseRemove = 0
	// CaseRemoveEntry 删除模式：删除整个条目
	CaseRemoveEntry CaseRemove = 1
)

// ActionsRegistry 操作注册表，用于验证操作的有效性
var ActionsRegistry = map[Action]bool{
	ActionAdd:    true,
	ActionRemove: true,
	ActionOutput: true,
}

// Action 操作类型：定义转换器可以执行的操作
type Action string

// IPType IP 地址类型：IPv4 或 IPv6
type IPType string

// CaseRemove 删除模式类型
type CaseRemove int

// Typer 类型接口：获取类型名称
type Typer interface {
	GetType() string
}

// Actioner 操作接口：获取操作类型
type Actioner interface {
	GetAction() Action
}

// Descriptioner 描述接口：获取描述信息
type Descriptioner interface {
	GetDescription() string
}

// InputConverter 输入转换器接口
// 负责从各种数据源读取 geoip 数据并转换为内部格式
type InputConverter interface {
	Typer
	Actioner
	Descriptioner
	// Input 处理输入数据，将结果添加到容器中
	Input(Container) (Container, error)
}

// OutputConverter 输出转换器接口
// 负责将容器中的 geoip 数据转换为各种输出格式
type OutputConverter interface {
	Typer
	Actioner
	Descriptioner
	// Output 处理输出数据，将容器内容输出到指定格式
	Output(Container) error
}

// IgnoreIPOption IP 类型忽略选项函数类型
type IgnoreIPOption func() IPType

// IgnoreIPv4 返回忽略 IPv4 的选项
func IgnoreIPv4() IPType {
	return IPv4
}

// IgnoreIPv6 返回忽略 IPv6 的选项
func IgnoreIPv6() IPType {
	return IPv6
}
