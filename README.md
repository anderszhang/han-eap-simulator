# hh_eap_simualator - 半导体设备自动化仿真系统

一个基于 Go + Vue + SQLite 的半导体EAP（Equipment Automation Programming）仿真系统。

## 功能特性

- ✅ 用户登录认证 (默认账号: admin/Forever211, PXJ158/eap123)
- ✅ 响应式Web界面
- ✅ 自动打开浏览器
- ✅ SQLite数据库存储
- ✅ RESTful API设计

## 技术栈

### 后端
- Go 1.21+
- Gin Web框架
- SQLite3数据库
- CORS支持

### 前端
- Vue 3
- Vue Router
- Axios
- Vite构建工具

## 快速开始

### 1. 构建和启动

#### 生产模式（推荐用于部署）

```bash
# 步骤1: 构建前后端
./build.sh

# 步骤2: 启动应用（使用编译好的静态文件）
./run.sh
```

#### 开发模式（用于前端调试）

```bash
# 启动开发模式（支持热更新和调试）
./run.sh dev
```

开发模式下：
- 后端运行在 `http://localhost:8080`
- 前端开发服务器运行在 `http://localhost:3000`
- 支持 Vue DevTools 调试
- 代码修改后自动热更新

### 2. 开发前端（可选）

如果要单独开发前端：

```bash
# 进入前端目录
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev

# 构建生产版本
npm run build
```

## 项目结构

```
hh_eap_simualator/
├── build.sh            # 构建脚本
├── run.sh              # 启动脚本
├── out/                # 构建输出目录
│   ├── hh_eap_simualator   # 后端可执行文件
│   └── frontend/
│       └── dist/      # 前端构建产物
├── backend/            # Go后端
│   ├── main.go         # Go后端主程序
│   ├── go.mod          # Go模块配置
│   ├── go.sum          # Go依赖锁定文件
│   ├── database/       # 数据库操作和数据库文件
│   │   └── eap.db    # SQLite数据库文件（运行后自动生成）
│   ├── handlers/       # HTTP处理器
│   ├── models/         # 数据模型
│   ├── middleware/     # 中间件
│   ├── utils/          # 工具函数
│   ├── repository/     # 数据仓库层
│   ├── service/        # 业务逻辑层
│   ├── migrations/     # 数据库迁移
│   ├── config/         # 配置文件
│   └── sml/          # SML相关逻辑
└── frontend/          # Vue前端
    ├── package.json    # 前端依赖配置
    ├── vite.config.ts  # Vite构建配置
    ├── tsconfig.json   # TypeScript配置
    ├── index.html      # HTML入口文件
    └── src/
        ├── main.ts     # Vue应用入口
        └── components/
            ├── Layout.vue           # 主布局
            ├── LoginPage.vue        # 登录页面
            ├── SuccessPage.vue      # 成功页面
            ├── EnginePage.vue       # 设备配置页面
            ├── RoleManagement.vue   # 角色管理页面
            ├── AutoReplayPage.vue   # 自动回放配置
            ├── SMLPage.vue          # SML编辑器
            └── CommunicationPage.vue # 通信流程展示
```

## API接口

### 登录接口
```
POST /api/login
Content-Type: application/json

{
  "username": "admin",
  "password": "Forever211"
}
```

响应：
```json
{
  "message": "Login successful",
  "user": {
    "id": 1,
    "username": "admin"
  }
}
```

## 默认账号

- 管理员: `admin` / `Forever211`
- 用户: `PXJ158` / `eap123`

## 开发说明

1. 后端运行在 `http://localhost:8080`（从 backend/ 目录启动）
2. 前端开发服务器运行在 `http://localhost:3000`（从 frontend/ 目录启动）
3. 生产环境下前端静态文件由Go服务器提供
4. 数据库文件会在首次运行时自动创建并初始化（backend/eap.db）

## 扩展功能建议

- [ ] JWT token认证
- [ ] 用户管理模块
- [ ] 设备仿真模块
- [ ] 配方管理
- [ ] 实时监控面板
- [ ] 日志系统
- [ ] 多语言支持

## 许可证

MIT License
