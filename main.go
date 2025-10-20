package main

import (
	"errors" // 导入标准库 errors 包，用于 errors.Is
	"fmt"
	"log"
	"time"

	// 使用你的实际模块路径
	"github.com/scott-x/redis-go-toolkit/redisclient"
)

func main() {
	// 1. 配置连接信息
	cfg := redisclient.Config{
		Addr:     "localhost:6379", // 请确保 Redis 服务器运行在此地址
		Password: "",
		DB:       0,
	}

	// 2. 创建并连接客户端
	rClient, err := redisclient.NewClient(cfg)
	if err != nil {
		// 使用 errors.Is 检查自定义连接错误
		if errors.Is(err, redisclient.ErrConnectionFailed) {
			log.Fatalf("无法连接到 Redis (ErrConnectionFailed): %v", err)
		}
		if errors.Is(err, redisclient.ErrInvalidConfig) {
			log.Fatalf("配置错误 (ErrInvalidConfig): %v", err)
		}
		// 其他初始化错误
		log.Fatalf("初始化 Redis 客户端失败: %v", err)
	}
	defer rClient.Close() // 确保在程序结束时关闭连接

	fmt.Println("Redis 客户端连接成功并初始化。")

	// --- 3. 字符串 (String) 操作 ---
	stringKey := "user:session:123"
	stringValue := "token-abcd-1234"
	expiration := 10 * time.Second

	// 设置 Key
	if err := rClient.SetString(stringKey, stringValue, expiration); err != nil {
		log.Printf("SetString 失败: %v", err)
	}
	fmt.Printf("SetString 成功: %s = %s\n", stringKey, stringValue)

	// 获取存在的 Key
	val, err := rClient.GetString(stringKey)
	if err != nil {
		log.Printf("GetString 存在的 Key 失败: %v", err)
	} else {
		fmt.Printf("GetString 成功: %s = %s\n", stringKey, val)
	}

	// 尝试获取不存在的 Key，并正确处理 ErrNil
	missingKey := "non_existent_key"
	_, err = rClient.GetString(missingKey)
	if err != nil {
		if errors.Is(err, redisclient.ErrNil) {
			fmt.Printf("GetString 成功处理 ErrNil: Key %s 不存在。\n", missingKey)
		} else {
			log.Printf("GetString 检查 Key %s 失败: %v", missingKey, err)
		}
	}

	// --- 4. Hash 操作 ---
	hashKey := "user:profile:456"

	// 设置 Hash 字段
	if err := rClient.HSet(hashKey, "username", "gopher_go"); err != nil {
		log.Printf("HSet username 失败: %v", err)
	}
	if err := rClient.HSet(hashKey, "email", "gopher@example.com"); err != nil {
		log.Printf("HSet email 失败: %v", err)
	}

	// 获取所有 Hash 字段
	profile, err := rClient.HGetAll(hashKey)
	if err != nil {
		log.Printf("HGetAll 失败: %v", err)
	} else {
		fmt.Printf("HGetAll 成功: %s = %v\n", hashKey, profile)
	}

	// --- 5. 清理 ---
	count, err := rClient.DeleteKey(stringKey, missingKey, hashKey)
	if err != nil {
		log.Printf("清理 Key 失败: %v", err)
	}
	fmt.Printf("清理成功，共删除了 %d 个 Key。\n", count)
}
