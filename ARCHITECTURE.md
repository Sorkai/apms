# 铝板系统后端架构

## 概览
此后端提供RESTful API，用于跟踪铝板从订购到安装的全过程。它采用清晰的分层架构，将HTTP、业务逻辑和持久化关注点隔离开来，同时对单个Go服务保持务实。

## 分层布局
```
panel-system-backend/
├── cmd/server          # 程序入口（连接依赖项，启动Gin）
├── internal
│   ├── api             # 路由器 + 中间件定义
│   ├── handlers        # HTTP适配器（DTO验证 + 响应映射）
│   ├── services        # 编排仓库的业务逻辑
│   ├── repository      # SQL查询 & 持久化模型
│   ├── models          # 共享DTOs / 请求+响应契约
│   └── auth            # JWT工具（签名/验证、声明）
├── pkg
│   ├── config          # 基于Viper的配置加载器
│   ├── database        # pgxpool初始化辅助工具
│   └── utils           # 哈希、响应辅助工具、Excel解析工具
└── db/migrations       # golang-migrate SQL文件
```

每个处理器仅依赖其服务；服务依赖仓库和辅助包。仓库从`pkg/database`接收`*pgxpool.Pool`，从不导入Gin或请求特定类型。

## 配置与引导
- `pkg/config`：从`.env`（通过Viper）和环境变量加载设置。键包括`SERVER_PORT`、`DATABASE_URL`、`JWT_SECRET`、`TOKEN_TTL`等。
- `pkg/database`：使用数据库URL构建pgxpool，并暴露`NewPool(ctx, cfg)`以及优雅关闭辅助工具。
- `cmd/server/main.go`：初始化配置、日志记录器、数据库连接池、仓库、服务、路由器，并启动HTTP服务器，带有适当的关闭处理。

## 认证与授权
- `internal/auth/token.go` 定义JWT声明（`user_id`、`org_id`、`role`）和辅助函数，使用`github.com/golang-jwt/jwt/v5`签名/验证令牌。
- `internal/api/middleware.go` 托管认证中间件，验证`Authorization: Bearer <token>`头，提取声明，将它们加载到Gin上下文中，并根据路由组执行基于角色的检查。

## 请求流程
1. `internal/api/router.go`中定义的Gin路由映射到按功能分组的处理器（auth/projects/orders/panels/admin）。
2. 处理器使用绑定标签验证输入，利用共享响应辅助工具，并调用相应的服务。
3. 服务实现域逻辑，如权限检查、Excel导入编排、发货统计聚合或铝板状态转换。
4. 仓库运行与代码紧密定义的SQL语句（使用pgx），返回服务转换为API模型的数据库模型。

## 数据库与迁移
- SQL架构逐字记录在`db/migrations/000001_init_schema.up.sql`中，以及删除所有对象的down迁移。
- 附加迁移（未来）将为新功能追加顺序文件。
- `make migrate-up`样式命令将运行golang-migrate，引用配置中的`DATABASE_URL`。

## 横切关注点
- **错误处理**：统一的JSON响应信封`{ "success": bool, "data": any, "error": string }`，在`pkg/utils/response.go`中有辅助函数。
- **日志记录**：目前使用标准库`log`（稍后可以换成zap）。
- **Excel导入**：`services.OrderService`通过excelize编排解析，并使用仓库在事务内upsert铝板类型并批量插入订单项。
- **铝板ID生成**：`services.PanelService`（或订单服务的供应商部分）使用提供的前缀和零填充计数器生成顺序ID，通过仓库约束确保唯一性。

## 测试策略
- 服务的单元测试（模拟仓库）涵盖角色检查和状态转换。
- 集成测试可以使用迁移启动测试数据库（未来工作）。

此计划指导即将进行的实现，以确保系统性地涵盖所有业务规则和API。
