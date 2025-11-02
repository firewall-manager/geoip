// error.go 错误定义
// 定义了库中使用的各种错误类型
package lib

import "errors"

var (
	// ErrDuplicatedConverter 转换器重复注册错误
	ErrDuplicatedConverter = errors.New("duplicated converter")
	// ErrUnknownAction 未知操作错误
	ErrUnknownAction = errors.New("unknown action")
	// ErrNotSupportedFormat 不支持的格式错误
	ErrNotSupportedFormat = errors.New("not supported format")
	// ErrInvalidIPType 无效的 IP 类型错误
	ErrInvalidIPType = errors.New("invalid IP type")
	// ErrInvalidIP 无效的 IP 地址错误
	ErrInvalidIP = errors.New("invalid IP address")
	// ErrInvalidIPLength 无效的 IP 地址长度错误
	ErrInvalidIPLength = errors.New("invalid IP address length")
	// ErrInvalidIPNet 无效的 IPNet 地址错误
	ErrInvalidIPNet = errors.New("invalid IPNet address")
	// ErrInvalidCIDR 无效的 CIDR 错误
	ErrInvalidCIDR = errors.New("invalid CIDR")
	// ErrInvalidPrefix 无效的前缀错误
	ErrInvalidPrefix = errors.New("invalid prefix")
	// ErrInvalidPrefixType 无效的前缀类型错误
	ErrInvalidPrefixType = errors.New("invalid prefix type")
	// ErrCommentLine 注释行错误（用于跳过注释行）
	ErrCommentLine = errors.New("comment line")
)
