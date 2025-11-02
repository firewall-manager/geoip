// test.go 测试插件
// 提供预定义的测试 CIDR 数据，用于测试转换功能
package special

import (
	"encoding/json"

	"github.com/Loyalsoldier/geoip/lib"
)

const (
	// entryNameTest 测试条目的名称
	entryNameTest = "test"
	// typeTest 插件类型标识符
	typeTest = "test"
	// descTest 插件描述
	descTest = "Convert specific CIDR to other formats (for test only)"
)

// testCIDRs 预定义的测试 CIDR 列表
var testCIDRs = []string{
	"127.0.0.0/8", // 本地回环地址段
}

func init() {
	// 注册输入转换器配置创建器
	lib.RegisterInputConfigCreator(typeTest, func(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
		return newTest(action, data)
	})
	// 注册输入转换器
	lib.RegisterInputConverter(typeTest, &test{
		Description: descTest,
	})
}

// newTest 创建测试转换器
// action: 操作类型（add 或 remove）
// data: JSON 配置数据（此插件不需要配置参数）
func newTest(action lib.Action, data json.RawMessage) (lib.InputConverter, error) {
	return &test{
		Type:        typeTest,
		Action:      action,
		Description: descTest,
	}, nil
}

// test 测试转换器结构
type test struct {
	Type        string       // 转换器类型
	Action      lib.Action   // 操作类型
	Description string       // 描述信息
}

func (t *test) GetType() string {
	return t.Type
}

func (t *test) GetAction() lib.Action {
	return t.Action
}

func (t *test) GetDescription() string {
	return t.Description
}

// Input 将预定义的测试 CIDR 添加到容器中
//
// 内部逻辑：
// 1. 创建名为 "test" 的新条目
// 2. 遍历预定义的测试 CIDR 列表，将每个 CIDR 添加到条目中
//    - 如果添加失败，返回错误
// 3. 根据操作类型执行：
//    - ActionAdd: 将条目添加到容器
//    - ActionRemove: 从容器中移除条目的前缀
// 该插件主要用于测试目的，提供预定义的测试数据
func (t *test) Input(container lib.Container) (lib.Container, error) {
	// 创建名为 "test" 的新条目
	entry := lib.NewEntry(entryNameTest)
	// 遍历预定义的测试 CIDR 列表
	for _, cidr := range testCIDRs {
		// 将每个 CIDR 添加到条目中
		if err := entry.AddPrefix(cidr); err != nil {
			return nil, err
		}
	}

	// 根据操作类型执行相应操作
	switch t.Action {
	case lib.ActionAdd:
		// 添加操作：将条目添加到容器
		if err := container.Add(entry); err != nil {
			return nil, err
		}
	case lib.ActionRemove:
		// 删除操作：从容器中移除条目的前缀
		if err := container.Remove(entry, lib.CaseRemovePrefix); err != nil {
			return nil, err
		}
	default:
		return nil, lib.ErrUnknownAction
	}

	return container, nil
}
