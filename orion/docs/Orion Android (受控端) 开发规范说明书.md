# Orion Android (受控端) 开发规范说明书 (V1.1)

## 1. 概述

Orion Android 是隧道系统的受控端。其核心职责是：

1. 注册并上报设备 ID 与随机生成的 Secret。
2. 建立并维持 WebRTC DataChannel 隧道。
3. 实现本地 ADB 端口（5555）与 DataChannel 的双向数据透传。
4. 提供前台服务常驻，并支持在系统应用模式下自动开启 ADB TCPIP 模式。

## 2. 技术栈与环境

- **UI 框架**: Jetpack Compose (Material 3)。
- **编程语言**: Kotlin 1.9+。
- **P2P 核心**: `org.webrtc:google-webrtc`。
- **依赖注入 (DI)**: `Koin` + `Koin Annotations` (使用 KSP 插件)。
- **架构模式**: MVVM + Clean Architecture。
- **后台策略**: Foreground Service + Notification。

## 3. 软件架构 (Clean Architecture)

遵循关注点分离原则，将系统划分为三层，通过接口进行层间通信。

### 3.1 领域层 (Domain Layer) - 纯 Kotlin 模块

- **职责**: 定义业务逻辑和抽象接口。
- **组件**:
  - `UseCase`: 单一业务场景（如：`StartTunnelUseCase`, `GetDeviceStatusUseCase`）。
  - `Repository Interface`: 定义数据访问规范。
  - `Model`: 纯 Kotlin 实体类（如：`P2pSession`, `StreamFrame`）。

### 3.2 数据层 (Data Layer)

- **职责**: 业务接口的实现与外部系统交互。
- **组件**:
  - `Repository Impl`: 实现 Domain 层的接口。
  - `WebRtcDataSource`: 封装 WebRTC 状态机。
  - `SocketDataSource`: 处理与本地 5555 端口的 TCP 通信。
  - `SignalingService`: 处理 HTTP/Poll 信令请求。

### 3.3 表现层 (Presentation Layer)

- **职责**: 处理 UI 显示与用户输入。
- **组件**:
  - `ViewModel`: 使用 `KoinViewModel` 管理状态。
  - `Compose Screens`: 声明式 UI 渲染。

## 4. 依赖注入规范 (Koin Annotations)

为了实现模块化解耦，各层使用注解自动生成注入代码。

### 4.1 模块定义

- **Repository/Service**: 使用 `@Single` 或 `@Factory` 注解。

- **ViewModel**: 使用 `@KoinViewModel` 显式标注。

- **组件扫描**: 每个核心包定义一个 Module 类并开启组件扫描。

  ```
  @Module
  @ComponentScan("com.orion.android.data")
  class DataModule
  ```

### 4.2 全局组装

在 `Application` 类中统一加载生成的模块：

```
startKoin {
    androidContext(this@OrionApp)
    modules(
        DataModule().module,
        DomainModule().module,
        UiModule().module
    )
}
```

## 5. ADB TCP 开启策略 (系统级支持)

根据应用权限等级，系统提供两种开启方式：

### 5.1 自动开启模式 (系统应用权限)

当应用打包为系统应用并放置在 `/system/priv-app/` 下时：

1. **属性设置**: 通过 `SystemProperties` 设置 `service.adb.tcp.port = 5555`。
2. **状态触发**: 调用底层接口重启 `adbd` 服务。
3. **安全检测**: 应用启动时需检测 `android.permission.WRITE_SECURE_SETTINGS`。

## 6. 二进制协议对齐 (与 PC 端一致)

必须严格遵守 `orion_pc_specs.md` 中定义的帧格式。

### 6.1 帧解析逻辑 (BigEndian)

1. **读取包头**: 4B StreamID + 4B PayloadLen + 1B Flag。
2. **逻辑分发**:
   - `0x01 (CONNECT)`: 触发 Data 层开启本地 TCP Socket。
   - `0x02 (DATA)`: 字节流写入已映射的 Stream。
   - `0x03 (CLOSE)`: 断开关联的本地 Socket 资源。
   - `0x04 (PING)`: 响应 `0x05 (PONG)`。

## 7. 前台服务 (OrionTunnelService)

服务是整个 P2P 隧道的生命周期载体。

- **生命周期**: ViewModel 通过调用 Service 控制隧道的启停。
- **资源复用**: Service 内部持有 `PeerConnectionFactory` 和单例 `DataChannel` 管理器。
- **状态反馈**: Service 通过 `Flow` 或 `LiveData` 向 UI 层推送当前连接详情。

## 8. 性能优化建议

- **协程调度**: Socket IO 使用 `Dispatchers.IO`，WebRTC 回调处理使用特定单线程 Executor。
- **内存池**: 针对 `ByteArray` 使用缓存池，避免在 ADB 高频数据交换时产生大量内存碎片。
- **自愈机制**: P2P 连接断开时，自动触发指数退避的信令重连策略。