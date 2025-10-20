# redis-go-toolkit

[](https://www.google.com/search?q=https://pkg.go.dev/github.com/scott-x/redis-go-toolkit)
[](https://www.google.com/search?q=https://goreportcard.com/report/github.com/scott-x/redis-go-toolkit)

`redis-go-toolkit` 是一个基于 `github.com/redis/go-redis/v9` 的 Go 语言 Redis 客户端封装库。它提供了简洁的 API，内置了连接池管理和统一的错误处理机制，旨在让您的 Go 应用能够更安全、更高效地使用 Redis。

## ✨ 特性

  * **统一的错误处理**: 将底层 `go-redis` 错误封装为库自定义错误，便于上层应用处理。
  * **连接池管理**: 自动处理连接的创建和复用。
  * **简洁的 API**: 封装了常用的 String, Hash 等数据结构操作。
  * **支持 Pipeline**: 提供高性能的批量操作方法。

## 🚀 安装

1.  确保您的项目已启用 Go Modules。

2.  使用 `go get` 命令安装此库：

    ```bash
    go get github.com/scott-x/redis-go-toolkit
    ```

## 🛠️ 如何使用

### 1\. 引入包和配置连接

首先，您需要导入 `redisclient` 包并定义您的连接配置。

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/scott-x/redis-go-toolkit/redisclient"
)

func main() {
	// 1. 配置连接信息
	cfg := redisclient.Config{
		Addr:     "localhost:6379", // 请替换为您的 Redis 服务器地址
		Password: "",               // 如果有密码请填写
		DB:       0,                // 数据库编号
	}

	// 2. 创建并连接客户端
	rClient, err := redisclient.NewClient(cfg)
	if err != nil {
		// 检查是否是连接失败的错误
		if errors.Is(err, redisclient.ErrConnectionFailed) {
			log.Fatalf("无法连接到 Redis: %v", err)
		}
		log.Fatalf("初始化 Redis 客户端失败: %v", err)
	}
	defer rClient.Close() // 确保在程序结束时关闭连接

	fmt.Println("Redis 客户端连接成功并初始化。")

    // ... 调用其他操作方法
}
```

### 2\. 字符串 (String) 操作

使用 `SetString` 和 `GetString` 进行基本的键值存储。

```go
    stringKey := "user:session:123"
    stringValue := "token-abcd-1234"
    expiration := 5 * time.Minute

    // 设置 Key，并设置过期时间
    err = rClient.SetString(stringKey, stringValue, expiration)
    if err != nil {
        log.Printf("SetString 失败: %v", err)
        return
    }

    // 获取 Key
    val, err := rClient.GetString(stringKey)
    if err != nil {
        // 推荐使用 errors.Is 检查 Key 是否不存在
        if errors.Is(err, redisclient.ErrNil) {
            fmt.Println("Key 不存在")
        } else {
            log.Printf("GetString 失败: %v", err)
        }
    } else {
        fmt.Printf("获取字符串成功: %s = %s\n", stringKey, val)
    }

    // 删除 Key
    rClient.DeleteKey(stringKey)
```

### 3\. Hash 操作

使用 `HSet` 和 `HGetAll` 操作 Redis Hash 数据结构。

```go
    hashKey := "user:profile:456"
    
    // 设置 Hash 字段
    err = rClient.HSet(hashKey, "username", "gopher_go")
    rClient.HSet(hashKey, "email", "gopher@example.com")
    
    // 获取所有 Hash 字段
    profile, err := rClient.HGetAll(hashKey)
    if err != nil {
        log.Printf("HGetAll 失败: %v", err)
    } else {
        fmt.Printf("获取 Hash 成功: %s = %v\n", hashKey, profile)
        // Output: user:profile:456 = map[email:gopher@example.com username:gopher_go]
    }
```

### 4\. 统一错误处理

`redis-go-toolkit` 导出了以下主要的自定义错误，您可以使用 `errors.Is()` 来进行判断：

| 错误变量 | 描述 | 对应底层错误 |
| :--- | :--- | :--- |
| `redisclient.ErrNil` | Key 不存在（或命令返回 `(nil)`）。 | `redis.Nil` |
| `redisclient.ErrConnectionFailed` | 连接 Redis 服务器失败（例如：地址错误、超时）。 | 底层网络错误 |
| `redisclient.ErrInvalidConfig` | 提供的配置无效（例如：`Addr` 为空）。 | 配置校验错误 |
| `redisclient.ErrOperationFailed` | 通用操作失败。 | 包装其他未特殊处理的 Redis 错误 |

**示例:**

```go
import "errors" // 导入标准库 errors

// ...

val, err := rClient.GetString("non_existent_key")
if errors.Is(err, redisclient.ErrNil) {
    // 处理 Key 不存在的情况
    fmt.Println("Key not found in Redis.")
} else if err != nil {
    // 处理其他错误
    log.Printf("Redis Get error: %v", err)
}
```

## 🤝 贡献

我们欢迎并鼓励社区贡献！如果您发现 Bug 或有新的功能建议，请随时提交 Issue 或 Pull Request。

## 许可证

## 本项目采用 [MIT 许可证](https://www.google.com/search?q=LICENSE)。

*请注意：在实际发布到 GitHub 后，请确保 [Go Reference] 和 [Go Report Card] 的链接指向您的实际仓库，并创建 `LICENSE` 文件。*