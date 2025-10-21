# QueryWeb3 - Web3 数据分析平台

使用 Go 语言重构的 Web3 数据分析平台后端服务，提供交易量统计和收益数据查询功能。

[English Documentation](README.md)

## 技术栈

- **Web 框架**: Go Fiber
- **ORM**: GORM
- **CLI 框架**: Cobra
- **配置管理**: Viper
- **数据库**: MySQL
- **缓存系统**: Redis
- **API 文档**: 自动生成

## 项目结构

```
query-web3/
├── cmd/
│   ├── server/          # 服务器入口
│   └── cli/             # CLI 工具入口
├── internal/
│   ├── config/          # 配置管理
│   ├── database/        # 数据库连接
│   ├── models/          # 数据模型
│   ├── schemas/         # 请求/响应结构
│   ├── handlers/        # HTTP 处理器
│   ├── server/          # 服务器配置
│   ├── cli/             # CLI 命令
│   ├── redis/           # Redis 缓存服务
│   ├── cache/           # 缓存接口定义
│   ├── logger/          # 日志系统
│   └── health/          # 健康检查
├── configs/             # 配置文件
├── docs/                # 文档目录
├── .env.example         # 环境变量示例
└── README.md            # 项目文档
```

## 快速开始

### 1. 环境要求

- Go 1.21+
- MySQL 8.0+

### 2. 安装依赖

```bash
go mod tidy
```

### 3. 配置数据库

创建 MySQL 数据库：

```sql
CREATE DATABASE query_web3 CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 4. 配置应用

复制环境变量文件：

```bash
cp .env.example .env
```

编辑 `.env` 文件，配置数据库和 Redis 连接信息：

```env
# 数据库配置
QUERY_WEB3_DATABASE_HOST=localhost
QUERY_WEB3_DATABASE_PORT=3306
QUERY_WEB3_DATABASE_USER=root
QUERY_WEB3_DATABASE_PASSWORD=your_password
QUERY_WEB3_DATABASE_NAME=query_web3

# Redis 配置
QUERY_WEB3_REDIS_HOST=localhost
QUERY_WEB3_REDIS_PORT=6379
QUERY_WEB3_REDIS_PASSWORD=
QUERY_WEB3_REDIS_DB=0
QUERY_WEB3_REDIS_POOL_SIZE=100
```

### 5. 运行应用

#### 方式一：使用 CLI 工具

```bash
# 构建 CLI 工具
go build -o query-web3 cmd/cli/main.go

# 执行数据库迁移
./query-web3 migrate

# 启动服务器
./query-web3 server
```

#### 方式二：直接运行服务器

```bash
go run cmd/server/main.go
```

### 6. 访问 API

服务器启动后，访问以下地址：

- API 根路径: http://localhost:8000
- API v1 文档: http://localhost:8000/api/v1

## API 接口

### 交易量统计

**POST** `/api/v1/vol-txns`

请求体：
```json
{
  "from_date": "2024-01-01",
  "to_date": "2024-01-31",
  "chain": "ethereum",
  "cycle": "daily"
}
```

### 收益数据查询

**POST** `/api/v1/yield`

请求体：
```json
{
  "date": "2024-01-01",
  "chain": "ethereum",
  "asset_type": "defi",
  "return_type": "lending",
  "token": "USDC",
  "page": 1,
  "page_size": 10
}
```

### 元数据查询

- **GET** `/api/v1/chains` - 获取区块链列表
- **GET** `/api/v1/cycles` - 获取统计周期列表
- **GET** `/api/v1/asset-types` - 获取资产类型列表
- **GET** `/api/v1/return-types` - 获取收益类型列表
- **GET** `/api/v1/tokens` - 获取代币列表（支持链和资产类型筛选）

## 开发

### 构建项目

```bash
# 构建服务器
go build -o bin/server cmd/server/main.go

# 构建 CLI 工具
go build -o bin/query-web3 cmd/cli/main.go
```

### 运行测试

```bash
go test ./...
```

### 代码格式化

```bash
go fmt ./...
```

## 部署

### Docker 部署

```dockerfile
FROM golang:1.21-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o main cmd/server/main.go

EXPOSE 8000

CMD ["./main"]
```

### 环境变量配置

所有配置都可以通过环境变量覆盖：

```bash
export QUERY_WEB3_DATABASE_HOST=mysql.example.com
export QUERY_WEB3_DATABASE_PORT=3306
export QUERY_WEB3_DATABASE_USER=app_user
export QUERY_WEB3_DATABASE_PASSWORD=secure_password
export QUERY_WEB3_DATABASE_NAME=query_web3
export QUERY_WEB3_SERVER_PORT=8080
```

## Redis 性能优化

QueryWeb3 项目集成了 Redis 缓存系统，显著提升了系统性能和响应速度。

### 缓存策略

#### 1. 元数据缓存
- **缓存对象**: 区块链网络、资产类型、收益类型、统计周期、代币列表
- **过期时间**: 1小时
- **性能提升**: 95-99%

#### 2. 查询结果缓存
- **缓存对象**: 交易统计、收益查询、代币列表查询结果
- **过期时间**: 30分钟
- **性能提升**: 97-98%

### 性能提升效果

| 场景 | 无缓存 QPS | 有缓存 QPS | 提升倍数 |
|------|------------|------------|----------|
| 元数据查询 | 200 | 5000 | 25x |
| 交易统计 | 50 | 1000 | 20x |
| 收益查询 | 30 | 800 | 26x |

### 并发能力提升
- **无缓存**: 支持 100-200 并发用户
- **有缓存**: 支持 1000-2000 并发用户
- **并发提升**: 5-10倍

### 优雅降级
- Redis 不可用时自动降级到数据库查询
- 记录警告日志但不中断服务
- 保证系统高可用性

### 详细文档
更多关于 Redis 性能优化的详细信息，请参阅 [Redis 性能优化指南](docs/redis-performance-guide.md)。

## 许可证

MIT License
