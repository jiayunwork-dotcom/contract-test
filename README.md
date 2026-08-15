# Contract Test Platform

一个面向微服务团队的契约测试管理平台，用于管理服务之间的接口契约，验证Provider是否兼容Consumer的期望，追踪哪些版本之间可以安全部署。

## 核心功能

- **契约管理**: 支持通过API上传契约文件，关联Consumer和Provider服务版本
- **验证引擎**: 自动回放契约中的请求，对比实际响应与期望响应
- **兼容性矩阵**: 记录每个Provider版本与Consumer版本之间的兼容状态
- **告警系统**: 检测到破坏性变更时生成告警
- **CI集成**: Webhook接口支持自动触发验证
- **服务拓扑**: 可视化服务依赖关系图

## 技术栈

- **后端**: Go + Gin
- **前端**: Svelte
- **数据库**: PostgreSQL
- **部署**: Docker Compose

## 快速开始

### 使用 Docker Compose 启动

```bash
# 构建并启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f
```

### 访问地址

- 前端界面: http://localhost
- 后端API: http://localhost/api
- 直接访问前端: http://localhost:5173
- 直接访问后端: http://localhost:8080

## API 接口

### 团队管理

```bash
# 创建团队
POST /api/teams
Content-Type: application/json
{
  "name": "Team A",
  "description": "Microservice Team A"
}

# 列出所有团队
GET /api/teams
```

### 服务管理

```bash
# 创建服务
POST /api/services
Content-Type: application/json
{
  "name": "order-service",
  "team_id": "team-uuid",
  "verification_url": "http://order-service:8080",
  "webhook_secret": "your-secret-key"
}

# 列出所有服务
GET /api/services
```

### 契约管理

```bash
# 上传契约
POST /api/contracts
Content-Type: application/json
{
  "consumer_name": "api-gateway",
  "consumer_version": "1.0.0",
  "provider_name": "order-service",
  "content": {
    "interactions": [
      {
        "description": "get order by id",
        "request": {
          "method": "GET",
          "path": "/api/orders/1",
          "headers": {},
          "body": null
        },
        "response": {
          "status": 200,
          "headers": {},
          "body": {
            "id": 1,
            "status": "pending"
          },
          "matchers": {
            "body": {
              "status": "^(pending|confirmed)$"
            }
          }
        }
      }
    ]
  }
}

# 列出所有契约
GET /api/contracts

# 按消费者查询
GET /api/contracts?consumer=api-gateway

# 按提供者查询
GET /api/contracts?provider=order-service
```

### 验证任务

```bash
# 触发验证
POST /api/verification/tasks
Content-Type: application/json
{
  "provider_name": "order-service",
  "provider_version": "2.0.0",
  "callback_url": "http://ci-system/webhook"
}

# 列出验证任务
GET /api/verification/tasks

# 获取任务详情
GET /api/verification/tasks/{taskId}

# 获取验证结果
GET /api/verification/tasks/{taskId}/results

# 取消任务
POST /api/verification/tasks/{taskId}/cancel
```

### 兼容性矩阵

```bash
# 获取兼容性矩阵
GET /api/matrix
GET /api/matrix?provider=order-service&consumer=api-gateway
```

### 告警

```bash
# 获取所有告警
GET /api/alerts

# 标记为已读
POST /api/alerts/{alertId}/read
```

### 服务拓扑

```bash
# 获取服务拓扑图
GET /api/topology
```

### CI Webhook

```bash
POST /api/webhook/deploy
X-Service-Name: order-service
X-Webhook-Signature: sha256=xxxx

{
  "version": "2.0.0",
  "callback_url": "http://ci-system/webhook"
}
```

## 验证规则

1. **状态码验证**: Provider返回的状态码必须与期望一致
2. **Body精确匹配**: 字段值必须完全一致，但允许多余字段
3. **正则匹配**: 使用matchers定义正则表达式模式

## 项目结构

```
.
├── backend/                 # Go后端
│   ├── main.go             # 入口文件
│   ├── handlers/            # HTTP处理器
│   ├── services/            # 业务逻辑
│   ├── models/              # 数据模型
│   └── database/            # 数据库相关
├── frontend/                # Svelte前端
│   ├── src/
│   │   ├── App.svelte      # 主应用
│   │   ├── Services.svelte  # 服务管理页面
│   │   ├── Contracts.svelte # 契约管理页面
│   │   ├── Verification.svelte # 验证任务页面
│   │   ├── Matrix.svelte    # 兼容性矩阵页面
│   │   ├── Topology.svelte  # 服务拓扑页面
│   │   └── Alerts.svelte   # 告警中心页面
│   ├── index.html
│   ├── vite.config.js
│   └── package.json
├── nginx/                  # Nginx配置
├── docker-compose.yml
└── README.md
```

## 核心概念

- **Consumer**: 消费者服务，声明对Provider的期望
- **Provider**: 提供者服务，提供API接口
- **Contract**: 契约文件，包含多个Interaction
- **Interaction**: 一次请求-响应对，包含请求描述和期望响应
- **Verification Task**: 验证任务，验证Provider版本的兼容性
- **Compatibility Matrix**: 兼容性矩阵，记录各版本间兼容状态

## 告警机制

当检测到以下情况时会触发告警：
- Provider新版本导致原本兼容的Consumer变为不兼容
- 按团队维度推送告警通知

## 验证超时配置

默认单个Interaction验证超时为5秒
同一Provider最多同时执行3个验证任务
