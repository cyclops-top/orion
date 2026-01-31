# Orion P2P 远程 ADB 调试工具开发文档

## 1. 项目简介

Orion 是一款基于 P2P（点对点）技术实现的远程 ADB 调试工具。它允许开发者通过互联网直接连接远程 Android 设备的 ADB 端口，而无需通过云服务器中转大流量数据，从而实现零带宽成本、低延迟的远程调试体验。

## 2. 核心架构

系统由三个核心组件组成：

1. **Orion Server (信令服务器)**：部署在固定 IP 服务器上，负责设备在线状态维护、身份验证及信令（SDP/ICE）中转。
2. **Orion Android (受控端)**：运行在 Android 设备上的 App，负责暴露本地 ADB 端口（5555）并通过 P2P 隧道转发数据。
3. **Orion PC (控制端)**：运行在 macOS (Apple Silicon) 上的命令行工具，负责发起连接并在本地映射一个随机 TCP 端口。

### 数据流向

```
ADB Client (PC) <-> Orion PC (Local TCP) <-> P2P Tunnel (WebRTC) <-> Orion Android <-> ADB Daemon (Local TCP 5555)
```

## 3. 技术选型

### 3.1 传输协议：WebRTC (DataChannel)

- **理由**：内置强大的 NAT 穿透能力（STUN/TURN），支持可靠传输（SCTP），在 P2P 连接失败时可自动降级为中转模式。
- **配置**：开启 `Ordered` (有序) 和 `Reliable` (可靠) 模式，以模拟 TCP 行为。

### 3.2 开发语言与库

- **Orion Server (Go)**：使用原生 `net/http`。
  - **集成 TURN (可选)**: `github.com/pion/turn/v3`
- **Orion PC (Go)**：
  - WebRTC 库：`github.com/pion/webrtc/v3`。
  - 网络库：原生 `net` 包。
- **Orion Android (Kotlin)**：
  - WebRTC SDK：`org.webrtc:google-webrtc`。
  - HTTP 客户端：`com.squareup.okhttp3:okhttp`。

## 4. 身份验证与安全设计

系统采用“弱中心化”的身份验证方案：

- **动态密钥**：Android 端在启动服务时生成一个随机的 `Secret`。
- **逻辑房间**：ID 与 Secret 共同构成一个逻辑上的通信信道。
- **服务器验证**：
  - 设备注册时需提交 `ID` 和 `Secret`。
  - 信令交换请求必须在 Header 中携带 `Secret`，服务器比对成功后才允许中转。
- **传输加密**：WebRTC DataChannel 强制使用 DTLS 加密，确保数据在公网传输的安全性。

## 5. 接口协议 (API Design)

### 5.1 设备注册 (Registration)

用于设备宣告在线并绑定密钥。

- **Endpoint**: `GET /register`
- **Params**:
  - `id`: 设备唯一标识
  - `secret`: 6-8 位密钥
- **Response**: `200 OK`

### 5.2 信令发送 (Signaling Send)

用于交换 WebRTC 的 Offer、Answer 和 ICE Candidate。

- **Endpoint**: `POST /send`

- **Headers**: `X-Orion-Secret: <SECRET>`

- **Body (JSON)**:

  ```
  {
    "type": "offer|answer|candidate",
    "data": "SDP信息或Candidate字符串",
    "from": "发送者ID",
    "to": "接收者ID"
  }
  ```

- **Response**: `200 OK`

### 5.3 信令拉取 (Signaling Poll)

客户端定时轮询或通过长连接获取属于自己的消息。同时返回服务器动态分配的 **ICE Server 配置**（包含内置的 TURN 凭证）。

## 6. 核心工作流程

### 第一阶段：初始化与发现

1. **Android 端**生成 `Secret` 并注册。
2. **用户**在 PC 端输入信息。

### 第二阶段：P2P 握手

1. **PC/Android** 从服务器获取内置 TURN 服务器的动态账号。
2. **双方**进行信令交换并尝试打洞。

### 第三阶段：TCP 桥接

1. **P2P 建立**后，数据流通过二进制多路复用协议进行转发。

## 7. 异常处理与降级方案

### 7.1 降级策略：P2P 失败 → 内置 TURN 中转

当 P2P 打洞失败时，WebRTC 自动切换至服务器内置的 Relay 服务，此时流量走服务器带宽，但调试不断连。

### 7.2 现实可行性分析

| **维度**     | **状态** | **说明**                                |
| ------------ | -------- | --------------------------------------- |
| **内置支持** | ✅ 完备   | 使用 Pion/TURN 库可直接在 Go 中启动服务 |
| **自动切换** | ✅ 自动   | ICE Agent 自动处理路径切换              |
| **部署成本** | 📉 降低   | 无需安装 Coturn，单一二进制文件管理     |

## 8. MacOS (Apple Silicon) 适配建议

- **架构优化**：Go 代码需使用 `GOARCH=arm64` 编译。
- **性能监控**：由于服务器可能处理中转流量，PC 端应监控 RTT（往返时延），提醒用户当前是否处于中转模式。

## 9. 多路复用设计 (Multiplexing)

### 9.1 设计必要性

支持并发的 TCP 连接映射，并确保在单一 DataChannel 隧道内实现状态隔离。

### 9.2 协议头格式 (Binary Protocol)

- **StreamID (4 Bytes)**: 逻辑连接标识。
- **Payload Length (4 Bytes)**: 负载字节长度。
- **Flag (1 Byte)**:
  - `0x01`: CONNECT (发起逻辑连接)
  - `0x02`: DATA (传输数据)
  - `0x03`: CLOSE (关闭逻辑连接)
  - `0x04`: PING (应用层心跳探测)
  - `0x05`: PONG (应用层心跳响应)

### 9.3 逻辑生命周期

包括 OPEN、DATA、CLOSE 三个阶段。

### 9.4 应用层活跃检测 (Keep-Alive)

为了应对“僵死连接”及 aggressive NAT，Orion 实现如下策略：

1. **心跳频率**：PC 端作为发起方，每 5 秒发送一个 `0x04 (PING)` 包（StreamID 设置为 0）。
2. **超时判定**：Android 端收到 PING 后立即回复 `0x05 (PONG)`。若 PC 端连续 3 次（15 秒）未收到回包，则认为 P2P 隧道已断开，立即关闭本地所有 TCP 监听器并尝试触发重新握手。

## 10. 集成化基础设施设计 (Integrated Infrastructure)

### 10.1 集成原理

信令服务器已知晓 ID/Secret，可直接将其映射为 TURN 的 Auth 凭证。

### 10.2 实现建议 (Go)

1. **UDP 端口池**：服务器启动时预留一段 UDP 端口用于流量转发。
2. **权限控制**：只有在注册表中的有效 ID 才能通过身份校验。