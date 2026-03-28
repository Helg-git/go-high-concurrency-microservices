# Go 高并发与微服务实战 — 配套代码仓库

> 配套代码仓库 | Go 1.22+

## 📦 仓库说明

本仓库是掘金小册《Go 高并发与微服务实战：从原理到生产级调优》的配套代码仓库，包含：
- 📝 可直接运行的 Go 代码示例（类型系统 → 并发编程 → 微服务架构）
- 🧪 单元测试 / Benchmark / Fuzzing 测试代码
- 🔧 生产级实战案例（API 网关、分布式锁、消息队列、链路追踪）

> 💡 **所有代码均可在 Go 1.22+ 环境直接运行，无需购买专栏即可使用。**

## 🚀 快速开始

```bash
# 1. 克隆仓库
git clone https://github.com/Helg-git/go-high-concurrency-microservices.git
cd go-high-concurrency-microservices

# 2. 查看某个章节的代码
cd ch01
go run main.go

# 3. 运行测试
cd ch37
go test -v ./...
```

## 📁 仓库结构

```
go-high-concurrency-microservices/
├── README.md
├── go.mod
├── ch01/                            # 第 1 章：环境搭建
├── ch02/                            # 第 2 章：类型系统（slice/map/channel）
├── ch03/                            # 第 3 章：defer/interface/错误处理
├── ch04/                            # 第 4 章：泛型/迭代器/json v2
├── ch05/                            # 第 5 章：反射与 unsafe
├── ch06/                            # 第 6 章：GMP 调度模型
├── ch07/                            # 第 7 章：Channel 底层原理
├── ch08/                            # 第 8 章：Channel 实战模式
├── ch09/                            # 第 9 章：sync 包全家桶
├── ch10/                            # 第 10 章：Context
├── ch11/                            # 第 11 章：并发模式（Worker Pool/Fan-In-Out/Pipeline）
├── ch12/                            # 第 12 章：并发安全（Data Race/竞态防御）
├── ch13/                            # 第 13 章：Part 2 小结
├── ch14/                            # 第 14 章：内存分配器（mcache/mcentral/mheap）
├── ch15/                            # 第 15 章：逃逸分析
├── ch16/                            # 第 16 章：sync.Pool 对象复用
├── ch17/                            # 第 17 章：GC 原理（三色标记/写屏障）
├── ch18/                            # 第 18 章：GC 调优（GOGC/GOMEMLIMIT）
├── ch19/                            # 第 19 章：pprof 与 benchmark
├── ch20/                            # 第 20 章：Part 3 小结
├── ch21/                            # 第 21 章：netpoller（epoll/kqueue）
├── ch22/                            # 第 22 章：HTTP 服务（标准库/Gin）
├── ch23/                            # 第 23 章：HTTP 性能优化
├── ch24/                            # 第 24 章：限流/熔断/降级
├── ch25/                            # 第 25 章：WebSocket 实战
├── ch26/                            # 第 26 章：gRPC + Protobuf
├── ch27/                            # 第 27 章：服务注册与发现（Nacos/Etcd/Consul）
├── ch28/                            # 第 28 章：分布式锁（Redis/Etcd）
├── ch29/                            # 第 29 章：分布式缓存（Redis/本地缓存）
├── ch30/                            # 第 30 章：消息队列（Kafka/RabbitMQ）
├── ch31/                            # 第 31 章：分布式追踪（OpenTelemetry）
├── ch32/                            # 第 32 章：微服务重构（Saga/缓存网关）
├── ch33/                            # 第 33 章：高并发 API 网关
├── ch34/                            # 第 34 章：跨链数据中台
├── ch35/                            # 第 35 章：K8s 部署与监控
├── ch36/                            # 第 36 章：项目工程化（Clean Architecture/slog）
├── ch37/                            # 第 37 章：测试体系（table-driven/mock/fuzzing）
├── ch38/                            # 第 38 章：面试高频题（上）
└── ch39/                            # 第 39 章：面试高频题（下）
```

## 📋 代码案例速查

### Part 1：重新认识 Go（ch01-05）

| 目录 | 内容 | 难度 |
|------|------|------|
| `ch02/` | slice 扩容、map 哈希冲突、channel 底层结构 | ⭐⭐ |
| `ch03/` | defer LIFO 顺序、interface 鸭子类型、错误处理模式 | ⭐⭐ |
| `ch04/` | 泛型约束、迭代器、json/v2 | ⭐⭐ |
| `ch05/` | reflect 类型判断、unsafe.Pointer 零拷贝 | ⭐⭐⭐ |

### Part 2：并发编程核心（ch06-13）

| 目录 | 内容 | 难度 |
|------|------|------|
| `ch06/` | GMP 调度模型、栈动态增长、抢占式调度 | ⭐⭐⭐ |
| `ch07/` | channel ring buffer、发送接收原理、原子性 | ⭐⭐⭐ |
| `ch08/` | 优雅关闭、超时控制、select 模式、Pipeline | ⭐⭐⭐ |
| `ch09/` | Mutex/RWMutex、WaitGroup 陷阱、Once 原理、Pool | ⭐⭐⭐⭐ |
| `ch10/` | Context 取消传播、超时、WithValue | ⭐⭐⭐ |
| `ch11/` | Worker Pool、Fan-In/Fan-Out、Pipeline、errgroup | ⭐⭐⭐⭐ |
| `ch12/` | Data Race 检测、竞态修复、安全计数器 | ⭐⭐⭐ |

### Part 3：内存与性能调优（ch14-20）

| 目录 | 内容 | 难度 |
|------|------|------|
| `ch14/` | TCMalloc、mcache/mcentral/mheap 分配流程 | ⭐⭐⭐ |
| `ch15/` | 逃逸分析场景、预分配、string/[]byte 零拷贝 | ⭐⭐⭐ |
| `ch16/` | sync.Pool 原理、GC 回收、JSON 复用、HTTP Context 复用 | ⭐⭐⭐⭐ |
| `ch17/` | 三色标记法、混合写屏障、STW | ⭐⭐⭐⭐ |
| `ch18/` | GOGC 调参、GOMEMLIMIT、Green Tea GC | ⭐⭐⭐ |
| `ch19/` | pprof CPU/内存分析、benchmark 写法 | ⭐⭐⭐ |

### Part 4：网络编程实战（ch21-25）

| 目录 | 内容 | 难度 |
|------|------|------|
| `ch21/` | netpoller、epoll/kqueue、TCP 粘包拆包 | ⭐⭐⭐⭐ |
| `ch22/` | Handler 中间件、Gin 路由组、生产 API 骨架 | ⭐⭐⭐ |
| `ch23/` | 超时配置、连接池、优雅关闭 | ⭐⭐⭐ |
| `ch24/` | 漏桶/令牌桶限流、三态熔断器、降级响应 | ⭐⭐⭐⭐ |
| `ch25/` | WebSocket 心跳、Hub 连接管理、生产级 WS | ⭐⭐⭐ |

### Part 5：微服务架构（ch26-31）

| 目录 | 内容 | 难度 |
|------|------|------|
| `ch26/` | gRPC 四种通信模式、拦截器 | ⭐⭐⭐ |
| `ch27/` | Consul/Etcd 注册发现、Watch 机制 | ⭐⭐⭐ |
| `ch28/` | Redis 分布式锁（SETNX+Lua）、Etcd 分布式锁 | ⭐⭐⭐⭐ |
| `ch29/` | go-redis Pipeline、缓存穿透/击穿/雪崩防御 | ⭐⭐⭐⭐ |
| `ch30/` | Kafka 可靠消费、RabbitMQ 死信队列/延迟队列 | ⭐⭐⭐⭐ |
| `ch31/` | OpenTelemetry + Jaeger 链路追踪、Context 传播 | ⭐⭐⭐⭐ |

### Part 6：生产级实战（ch32-35）

| 目录 | 内容 | 难度 |
|------|------|------|
| `ch32/` | 单体→微服务重构、Saga 模式、三级缓存网关 | ⭐⭐⭐⭐⭐ |
| `ch33/` | API 网关（限流+熔断+负载均衡+优雅关闭） | ⭐⭐⭐⭐⭐ |
| `ch34/` | 跨链数据中台（Bloom 去重、指数退避、Kafka） | ⭐⭐⭐⭐⭐ |
| `ch35/` | Prometheus 指标注册、监控中间件 | ⭐⭐⭐ |

### Part 7：工程化与面试（ch36-39）

| 目录 | 内容 | 难度 |
|------|------|------|
| `ch36/` | slog 结构化日志、HTTP 日志中间件 | ⭐⭐ |
| `ch37/` | table-driven 测试、mock/stub、httptest、fuzzing | ⭐⭐⭐ |
| `ch38/` | 并发面试题（channel/hchan/producer-consumer） | ⭐⭐⭐ |
| `ch39/` | 内存/网络/微服务面试题（逃逸/GC/分布式锁） | ⭐⭐⭐ |

## 📋 环境要求

- Go 1.22+
- 部分章节需要第三方依赖（gin、gorilla/websocket、go-redis 等），运行 `go mod tidy` 安装

## 🔗 相关链接

- 📖 **掘金小册主页**（即将上架）
- 🐛 问题反馈：[GitHub Issues](https://github.com/Helg-git/go-high-concurrency-microservices/issues)

## 📄 License

MIT
