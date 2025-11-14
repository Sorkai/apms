# 铝板跟踪与订单管理系统 (APMS)

用于跟踪铝板订单从创建到安装全过程的后端API。该服务采用分层Go架构，使用Gin、PostgreSQL (pgx)和JWT认证。

## 技术栈
- Go 1.21+
- Gin HTTP框架
- PostgreSQL 15+ 配合 pgxpool
- JWT (github.com/golang-jwt/jwt/v5)
- Viper用于配置管理 + `.env`文件
- golang-migrate SQL迁移工具
- Excelize用于.xlsx文件解析
- bcrypt用于密码哈希

## 项目结构
```
cmd/server             # 主入口
internal/api           # 路由器 + 中间件
internal/handlers      # HTTP适配器
internal/services      # 业务逻辑
internal/repository    # pgx SQL访问层
internal/models        # 数据传输对象(DTOs)
internal/auth          # JWT辅助工具
pkg/config             # Viper配置加载器
pkg/database           # pgxpool工厂
pkg/utils              # 响应、哈希、Excel辅助工具
db/migrations          # SQL架构文件
```

## 快速开始
1. 复制示例环境文件并调整配置值：
   ```bash
   cp .env.example .env
   ```
2. 确保PostgreSQL正在运行，且`DATABASE_URL`中的用户可以创建APMS数据库。
3. 运行迁移（需要[golang-migrate](https://github.com/golang-migrate/migrate)）：
   ```bash
   migrate -database "$DATABASE_URL" -path db/migrations up
   ```
4. 启动API：
   ```bash
   go run ./cmd/server
   ```

服务器监听`SERVER_PORT`（默认8080）。

## 测试
运行所有包的编译测试：
```bash
go test ./...
```

## API概览
所有端点位于`/api/v1`下，返回格式为`{ "success": bool, "data"|"error": ... }`。

- `POST /auth/login` – 用户名/密码登录并颁发JWT令牌
- 甲方路由（需要Client组织）：创建/列出项目、创建订单、上传Excel订单明细、获取订单状态
- 乙方路由：列出分配的订单、创建发货批次、批量生成带顺序ID的铝板
- 施工队路由：签收铝板（设置为`Received`）、安装铝板（转换为`Installed`）
- 管理员路由：创建组织和用户（仅限管理员）

参考`ARCHITECTURE.md`了解更深入的设计说明。
