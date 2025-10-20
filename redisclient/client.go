package redisclient

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisClient 结构体封装了 go-redis 客户端，
// 方便进行连接管理和操作。
type RedisClient struct {
	Client *redis.Client
	ctx    context.Context
}

// Config 结构体用于配置 Redis 连接选项
type Config struct {
	Addr     string // 例如: "localhost:6379"
	Password string // 密码 (没有则为空)
	DB       int    // 数据库编号
}

// NewClient 用于创建并连接到 Redis 服务器。
// 它接收一个 Config 结构体来配置连接。
func NewClient(cfg Config) (*RedisClient, error) {
	// 简单的配置校验
	if cfg.Addr == "" {
		return nil, ErrInvalidConfig
	}

	ctx := context.Background()

	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: 10, // 连接池大小，可根据需求调整
	})

	// 检查连接是否成功
	_, err := client.Ping(ctx).Result()
	if err != nil {
		// 使用 fmt.Errorf 的 %w 包装，并将自定义的 ErrConnectionFailed 放在前面
		// 这样用户可以使用 errors.Is(err, redisclient.ErrConnectionFailed) 来判断连接问题
		return nil, fmt.Errorf("%w: %v", ErrConnectionFailed, err)
	}

	return &RedisClient{
		Client: client,
		ctx:    ctx,
	}, nil
}

// Close 用于关闭 Redis 连接。
func (r *RedisClient) Close() error {
	return r.Client.Close()
}

// --- 基础操作方法 (使用 WrapError 进行错误处理) ---

// SetString 设置一个字符串键值对，并设置过期时间
func (r *RedisClient) SetString(key string, value string, expiration time.Duration) error {
	err := r.Client.Set(r.ctx, key, value, expiration).Err()
	// 包装任何潜在的底层错误
	return WrapError(err)
}

// GetString 获取一个字符串键的值
// 返回值：值，错误。如果 Key 不存在，错误将是 redisclient.ErrNil
func (r *RedisClient) GetString(key string) (string, error) {
	val, err := r.Client.Get(r.ctx, key).Result()
	if err != nil {
		// 包装底层错误。如果底层是 redis.Nil，WrapError 将返回 redisclient.ErrNil
		return "", WrapError(err)
	}
	return val, nil
}

// DeleteKey 删除一个或多个键
// 返回值：被删除的键的数量，错误
func (r *RedisClient) DeleteKey(keys ...string) (int64, error) {
	count, err := r.Client.Del(r.ctx, keys...).Result()
	if err != nil {
		// 包装底层错误
		return 0, WrapError(err)
	}
	return count, nil
}

// HSet 设置 Hash 字段
func (r *RedisClient) HSet(key string, field string, value interface{}) error {
	err := r.Client.HSet(r.ctx, key, field, value).Err()
	// 包装底层错误
	return WrapError(err)
}

// HGetAll 获取 Hash 中所有的字段和值
// 返回值：map[string]string，错误
func (r *RedisClient) HGetAll(key string) (map[string]string, error) {
	result, err := r.Client.HGetAll(r.ctx, key).Result()
	if err != nil {
		// 包装底层错误
		return nil, WrapError(err)
	}
	return result, nil
}

// --- 示例：使用事务 (Pipeline) 的方法 ---

// SetAndExpireInPipeline 在单个 pipeline 中设置值和过期时间，提高效率。
func (r *RedisClient) SetAndExpireInPipeline(key string, value string, expiration time.Duration) error {
	_, err := r.Client.Pipelined(r.ctx, func(pipe redis.Pipeliner) error {
		pipe.Set(r.ctx, key, value, 0)      // 先设置值，过期时间设为 0
		pipe.Expire(r.ctx, key, expiration) // 再设置过期时间
		return nil
	})

	// 包装 pipeline 执行过程中可能遇到的错误
	return WrapError(err)
}
