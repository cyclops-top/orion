# Orion Server 技术规格说明书 (V1.2)

## 1. 概述

Orion Server 是整个 P2P 隧道系统的核心中枢，承担着“信令交换”、“身份鉴权”和“流量中转（保底策略）”三大职责。为了实现单文件部署和极简运维，服务器采用 Go 语言编写，将传统的信令逻辑与 TURN 服务集成在一个进程中。

## 2. 核心模块架构

### 2.1 设备状态管理器 (Device Registry)

- **职责**：维护所有在线终端（Android/PC）的元数据。
- **存储结构**：使用带锁的内存 Map（Concurrent Map），以 `DeviceID` 为键，存储包含 `Secret`、`LastSeen` 时间戳以及“逻辑消息队列”的结构体。
- **清理机制**：内部定时器每 30 秒执行一次全量扫描，移除超过 60 秒未发送心跳（或未进行 Poll 操作）的僵死设备。

### 2.2 信令路由模块 (Signaling Router)

- **职责**：实现非对称的异步消息分发。
- **队列逻辑**：每个设备拥有一个先进先出（FIFO）的信令队列。当发送方提交 SDP 或 ICE 信息时，服务器根据目标 ID 压入对应的队列。
- **交付保障**：由于采用 HTTP 轮询（Poll）模式，服务器在消息被取走后即刻从内存中销毁，确保内存占用受控。

### 2.3 集成化 TURN 引擎

- **基于协议**：实现 RFC 5766 (TURN) 和 RFC 5389 (STUN)。
- **中转分配**：当客户端打洞失败请求 Relay 时，引擎在预设的 UDP 端口池中分配动态端口。
- **认证同步**：TURN 的 `Long-Term Credential` 验证逻辑直接挂钩服务器的设备管理器，实现一次登录、全局授权。

## 3. 详细 API 行为规格

### 3.1 注册与心跳 (Register/Heartbeat)

- **行为**：客户端启动后首个调用的接口。若 ID 已被占用且密钥不符，返回错误；若密钥一致或 ID 为新，则重置该 ID 的所有状态。
- **状态维护**：每次调用该接口均会刷新设备的 `LastSeen` 时间，从而充当应用层心跳。

### 3.2 深度信令交换 (Signaling Push/Pull)

- **Push 流程**：
  1. 解析 HTTP Header 中的 `X-Orion-Secret`。
  2. 校验 `From` 设备是否存在且密钥正确。
  3. 查找 `To` 设备是否存在。
  4. 若通过，将消息包（JSON 格式）存入 `To` 的内存队列。
- **Pull 流程**：
  1. 客户端发起带 ID 和 Secret 的请求。
  2. 服务器检索队列，若为空，返回空数组；若不为空，将队列内所有信令包一次性返回并清空。

## 4. 集成 TURN 服务细节

### 4.1 认证机制优化

- 传统 TURN 需要预设静态用户，Orion Server 实现了动态 Auth 接口。当 `pion/turn` 收到请求时，会回调服务器内部函数，服务器根据请求中的用户名寻找对应的 `ID`，并使用对应的 `Secret` 进行 HMAC-SHA1 运算验证。

### 4.2 端口池管理

- **范围配置**：建议预留 `49152–65535` 范围内的 UDP 端口。
- **配额限制**：为防止单台设备滥用中转资源，每个 `ID` 在同一时间内仅允许建立有限数量的分配（Allocation）。

## 5. 安全性设计 (Security Model)

### 5.1 逻辑隔离

- 虽然所有信令在同一内存空间处理，但服务器通过严格的密钥比对确保：
  - A 无法监听 B 的消息队列。
  - A 无法伪造 B 的身份向 C 发送虚假信令。

### 5.2 流量防护

- **速率限制**：针对 `/send` 接口实施 IP 级别的请求频率限制（Rate Limiting），防止恶意客户端发起信令洪水攻击导致服务器 OOM。
- **包体大小限制**：SDP 和 ICE 信息通常很小，服务器强制限制 Body 大小不得超过 64KB。

## 6. 性能与并发处理

### 6.1 Go 协程模型

- 每个 HTTP 请求由独立的 Goroutine 处理。
- TURN 服务的异步 I/O 读写使用单独的 Goroutine 池，避免阻塞信令分发通道。

### 6.2 零拷贝转发

- 在触发降级进入 TURN 中转模式时，服务器内部直接在内核态或通过最小化拷贝的方式在两个 UDP Socket 之间转发数据包，以降低 CPU 负载。

## 7. 开发与环境适配建议

### 7.1 macOS 开发支持

- 开发者在 macOS (Apple Chip) 环境下开发时，可直接编译为本地二进制进行功能自测。
- 利用 Go 的交叉编译能力（`GOOS=linux GOARCH=amd64` 或 `arm64`）一键生成目标服务器的部署文件。

### 7.2 运维监控指标

服务器应向外部暴露基础指标：

- 当前在线设备数。
- 活动中的 TURN 中转连接数。
- 中转带宽实时统计。

## 8. 部署与配置规范

### 8.1 配置参数 (环境变量)

服务器通过环境变量进行参数注入：

| 变量名            | 说明                           | 默认值      |
| ----------------- | ------------------------------ | ----------- |
| `ORION_HTTP_PORT` | 信令服务器监听端口             | `8080`      |
| `ORION_PUBLIC_IP` | 服务器公网 IP (用于 TURN 宣告) | 必填        |
| `ORION_TURN_PORT` | TURN 服务监听端口 (UDP/TCP)    | `3478`      |
| `ORION_MIN_PORT`  | TURN 中转端口池起始            | `49152`     |
| `ORION_MAX_PORT`  | TURN 中转端口池结束            | `65535`     |
| `ORION_REALM`     | TURN 服务域名/领域标识         | `orion.p2p` |

### 8.2 网络防火墙策略

- **TCP 8080**: 信令交换 API。
- **UDP/TCP 3478**: STUN/TURN 基础服务。
- **UDP 49152-65535**: TURN 动态分配的中转数据端口池。

## 9. 软件架构与代码规范 (Standard Layered Architecture)

Orion Server 遵循标准的四层架构设计，确保关注点分离（Separation of Concerns）。

### 9.1 分层职责描述

1. **接口层 (Interface Layer / Delivery)**
   - **职责**：处理外部输入。包括 HTTP 路由、Handler 函数解析、及 TURN 协议的监听入口。
   - **要求**：仅负责解析请求、参数校验和格式化响应。严禁在此层编写业务逻辑。
2. **应用逻辑层 (Application / Service Layer)**
   - **职责**：核心业务编排。如“执行设备注册”、“协调信令分发”。
   - **要求**：该层调用领域层模型。
3. **领域模型层 (Domain Layer)**
   - **职责**：定义核心实体（Device, Message, Session）及其原始行为。
   - **要求**：保持纯粹，定义“存储接口（Repository Interface）”。
4. **基础设施层 (Infrastructure Layer)**
   - **职责**：提供技术支持。如基于内存的 Repository 实现、环境变量加载驱动。

### 9.2 依赖注入设计 (Dependency Injection with Wire)

为了解决分层架构中的依赖耦合问题，系统引入 `google/wire` 进行编译时依赖注入。

#### 9.2.1 ProviderSet 模式

每个模块（包）应在其目录下定义一个 `ProviderSet`。这保证了模块的自描述性，使得主模块只需引用各个模块的 Provider 即可。

- **基础设施层 (`infra` 包)**： 定义 `infra.ProviderSet = wire.NewSet(NewMemoryRepository, NewConfigLoader)`。
- **服务层 (`service` 包)**： 定义 `service.ProviderSet = wire.NewSet(NewDeviceService, NewSignalingService)`。
- **接口层 (`api` 包)**： 定义 `api.ProviderSet = wire.NewSet(NewHttpServer, NewTurnServer)`。

#### 9.2.2 模块组装逻辑

在程序的启动目录（如 `cmd/orion-server`）编写 `wire.go`，通过组装各层的 `ProviderSet` 实现最终对象的注入：

```
// wire.go 逻辑示意 (非具体代码)
func InitializeApp() (*App, error) {
    wire.Build(
        infra.ProviderSet,
        service.ProviderSet,
        api.ProviderSet,
        wire.Struct(new(App), "*"),
    )
    return nil, nil
}
```

### 9.3 工程目录结构

```
/cmd/orion-server/
    wire.go             # 依赖注入编排文件
    main.go             # 程序启动入口
/internal/
    /api/               # 接口层：HTTP Handler & ProviderSet
    /turn/              # 接口层：TURN 逻辑 & ProviderSet
    /service/           # 业务逻辑层：核心服务 & ProviderSet
    /domain/            # 领域层：模型定义
    /infra/             # 基础设施层：存储实现、配置 & ProviderSet
/pkg/                   # 可导出的公共工具
```

### 9.4 核心编程规范

- **构造函数约束**：所有结构体应提供对应的 `New` 构造函数，并作为 `ProviderSet` 的成员导出。
- **面向接口编程**：Service 层必须通过 `domain` 中定义的接口与 Repository 交互，Wire 会自动根据 `New` 函数的返回类型进行注入。
- **并发安全**：针对全局状态必须使用 `sync.RWMutex` 或分段锁保护。
- **错误处理**：遵循“失败优先”原则，所有构造函数若初始化失败必须返回 `error`。

### 9.5 性能准则

- **减少分配**：复用缓冲，减少 GC 压力。
- **异步解耦**：清理 Worker 独立运行。