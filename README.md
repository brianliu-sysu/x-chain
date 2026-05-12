# x-chain

用 Go 实现的区块链相关原型：**区块与交易模型**、**ECDSA 签名**、以及基于 **本地内存传输** 的网络演示。适合作为学习或后续扩展共识、持久化、P2P 的起点。

## 功能概览

- **core**：区块头、交易列表、区块哈希与 ECDSA 校验；`gob` 编码头部字节用于签名
- **crypto**：P-256 密钥对、签名/验签、从公钥派生 `types.Address`
- **types**：32 字节 `Hash`、地址类型
- **network**：`Transport` 抽象、`LocalTransport`、简易 `Server`（消费 RPC 并打印负载）

当前示例程序会连接两个本地 transport，并每秒向对端发送 `hello world`，在控制台观察收发。

## 环境要求

- [Go](https://go.dev/dl/)，版本与 `go.mod` 中声明的一致（建议安装最新稳定版后按模块提示调整）

## 快速开始

```bash
# 编译（输出二进制 x-chain）
make build

# 运行演示
make run

# 运行全部测试
make test

# 删除编译产物
make clean
```

不使用 Makefile 时：

```bash
go build -o x-chain ./cmd/main.go
./x-chain
go test ./...
```

## 项目结构

```
.
├── cmd/main.go          # 入口：双 LocalTransport + Server 演示
├── core/                # 区块、交易、编码与哈希接口
├── crypto/              # 密钥对与签名
├── types/               # Hash、Address
├── network/             # Transport、LocalTransport、Server、RPC
├── Makefile
└── go.mod
```

## 说明与限制

- `Transaction.Encode` / `Decode` 目前为占位实现，后续可接入真实序列化格式。
- 网络层为进程内 **LocalTransport**，尚未实现真实 TCP/P2P 协议栈。
- 主程序监听 `Ctrl+C` 后退出。

## 贡献与许可

欢迎提 Issue / PR。如需开源分发，请自行添加 `LICENSE` 文件并声明许可条款。
