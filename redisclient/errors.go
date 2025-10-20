package redisclient

import (
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// 定义一些自定义的错误变量，这些错误可以由库的公共方法返回。

var (
	// ErrNil 对应于 Redis 返回的空值 (nil)，通常用于表示 key 不存在。
	// 它封装了 go-redis/v9 中的 redis.Nil 错误。
	ErrNil = errors.New("redis: key does not exist")

	// ErrInvalidConfig 用于表示传入的配置结构体无效，例如 Addr 为空。
	ErrInvalidConfig = errors.New("redis: invalid configuration provided")

	// ErrConnectionFailed 用于表示尝试连接 Redis 服务器时发生的错误。
	// 实际的连接错误细节应被包装在其中。
	ErrConnectionFailed = errors.New("redis: failed to establish connection")

	// ErrOperationFailed 用于表示特定的 Redis 操作执行失败。
	ErrOperationFailed = errors.New("redis: operation failed")
)

// WrapError 是一个辅助函数，用于将底层的 go-redis 错误
// 转换或包装成库定义的错误类型，以便上层应用更容易处理。
//
// 这样做的好处是，上层应用只需要导入你的库，而不需要关心
// 底层使用的是哪个 Redis 客户端库 (如 go-redis/v9)。
func WrapError(err error) error {
	if err == nil {
		return nil
	}

	// 检查是否是 Key 不存在的错误
	if errors.Is(err, redis.Nil) {
		return ErrNil
	}

	// 实际项目中，你可以根据需要添加更多针对特定 go-redis 错误的检查，
	// 并将其映射到你的自定义错误。

	// 对于所有其他错误，可以包装为更通用的错误或直接返回原始错误。
	// 这里返回一个包装了原始错误的通用操作失败错误，保留原始错误信息。
	return fmt.Errorf("%w: %v", ErrOperationFailed, err)
}
