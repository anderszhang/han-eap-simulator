# HH EAP Simulator - 半导体设备自动化仿真系统

一个基于 Go + Vue + SQLite 的半导体EAP（Equipment Automation Programming）仿真系统。

## 功能特性

- ✅ 用户登录认证（首次启动配置管理员账号，无内置登录密码）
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
# 内部完整构建，前端默认取自相邻的 ../hh-eap-simulator-community，
# 并包含当前私有 migrations 数据
./build.sh

# 步骤2: 启动应用（使用编译好的静态文件）
JWT_SECRET='replace-with-at-least-32-random-characters' \
INITIAL_ADMIN_PASSWORD='replace-with-a-strong-password' \
./run.sh
```

#### 开发模式（用于前端调试）

```bash
# 启动开发模式（支持热更新和调试）
JWT_SECRET='development-signing-secret-at-least-32-characters' \
INITIAL_ADMIN_PASSWORD='development-admin-password' \
./run.sh dev
```

开发模式下：
- 后端运行在 `http://localhost:8080`
- 前端开发服务器由相邻的 `../hh-eap-simulator-community` 仓库运行在 `http://localhost:3000`
- 支持 Vue DevTools 调试
- 代码修改后自动热更新

可在仓库根目录创建不入库的 `.env.local`，避免每次启动重复输入本地配置：

```bash
JWT_SECRET=development-signing-secret-at-least-32-characters
INITIAL_ADMIN_PASSWORD=development-admin-password
DB_KEY=your-existing-development-database-key
FRONTEND_DIR=../hh-eap-simulator-community
```

### 2. 开发前端

前端源码的唯一开发位置是独立仓库：

```bash
# 进入相邻前端仓库
cd ../hh-eap-simulator-community

# 安装依赖
npm ci

# 启动开发服务器
npm run dev

# 构建生产版本
npm run build
```

## 项目结构

```
playground/
├── hh-eap-simulator-community/ # 前端源码唯一开发仓库
└── eap_simulator/            # 私有后端与发行打包仓库
    ├── build.sh              # 从 community 仓库构建内部发行包
    ├── run.sh                # 启动后端及 community 前端开发服务器
    ├── out/                  # 构建输出目录
    │   ├── hh_eap_simualator # 后端可执行文件
    │   └── frontend/
    │       └── dist/         # 前端构建产物
    ├── backend/              # Go后端
    │   ├── main.go           # Go后端主程序
    │   ├── go.mod            # Go模块配置
    │   ├── go.sum            # Go依赖锁定文件
    │   ├── database/         # 数据库操作和数据库文件
    │   │   └── eap.db        # SQLite数据库文件（运行后自动生成）
    │   ├── handlers/         # HTTP处理器
    │   ├── models/           # 数据模型
    │   ├── middleware/       # 中间件
    │   ├── utils/            # 工具函数
    │   ├── repository/       # 数据仓库层
    │   ├── service/          # 业务逻辑层
    │   ├── migrations/       # 数据库迁移
    │   ├── config/           # 配置文件
    │   └── sml/              # SML相关逻辑
    └── frontend/             # 迁移前旧副本，不再作为开发/构建源
        ├── package.json      # 前端依赖配置
        ├── vite.config.ts    # Vite构建配置
        ├── tsconfig.json     # TypeScript配置
        ├── index.html        # HTML入口文件
        └── src/
            ├── main.ts       # Vue应用入口
            └── components/
                ├── Layout.vue            # 主布局
                ├── LoginPage.vue         # 登录页面
                ├── SuccessPage.vue       # 成功页面
                ├── EnginePage.vue        # 设备配置页面
                ├── RoleManagement.vue    # 角色管理页面
                ├── AutoReplayPage.vue    # 自动回放配置
                ├── SMLPage.vue           # SML编辑器
                └── CommunicationPage.vue # 通信流程展示
```

私有仓库中的 `frontend/` 仅保留为迁移过程中的旧副本；新修改必须提交到 `hh-eap-simulator-community`，避免两份源码漂移。

## API接口

### 登录接口
```
POST /api/login
Content-Type: application/json

{
  "username": "admin",
  "password": "<INITIAL_ADMIN_PASSWORD>"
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

## 运行配置

| 环境变量 | 用途 | 要求 |
| --- | --- | --- |
| `JWT_SECRET` | JWT 签名密钥 | 服务启动必填，至少 32 个字符 |
| `INITIAL_ADMIN_USERNAME` | 新数据库的管理员用户名 | 可选，默认 `admin` |
| `INITIAL_ADMIN_PASSWORD` | 新数据库管理员密码；升级历史默认管理员账号时也需要 | 初始化/升级时必填，至少 12 个字符 |
| `DB_PATH` | SQLite 数据库路径 | 可选 |
| `DB_KEY` | SQLite 加密密钥 | 部署时应显式配置 |
| `CORS_ALLOWED_ORIGINS` | 跨域允许来源，逗号分隔 | 独立部署前端时配置 |
| `FRONTEND_DIST_DIR` | 后端托管的前端构建目录 | 可选，默认 `./frontend/dist` |
| `FRONTEND_DIR` | 本地开发/构建使用的前端源码目录 | 可选，默认 `../hh-eap-simulator-community` |

已有数据库中的明文密码会在服务启动时升级为 bcrypt 哈希。若数据库仍包含历史默认管理员密码，启动时必须传入新的 `INITIAL_ADMIN_PASSWORD`；历史演示用户将被禁用。
如果已有数据库使用 `DB_KEY` 加密，升级启动时必须继续提供原密钥；启动脚本不再内置数据库密钥。

## 公开发行包

当前 `backend/migrations/` 和 `resource/` 含有暂不可公开的数据，不得复制到 public 仓库或公开 Release。公开发行构建必须提供经过审查和脱敏的迁移目录：

```bash
PUBLIC_MIGRATIONS_DIR=/path/to/sanitized-migrations ./build-public-release.sh
```

该脚本会拒绝直接使用 `backend/migrations/`，只打包前端产物、后端二进制、空数据库目录和指定的公开迁移文件。在可公开种子准备完成前，不生成可对外下载的完整运行包。

公开前端仓库初次生成使用（仅适用于首次引导，不用于后续同步）：

```bash
./export-community-frontend.sh ../hh-eap-simulator-community
```

导出脚本会创建独立且不继承当前历史的 Git 仓库，并排除内部 Excel 模板及 agent 开发说明。
公开前端源码在导出仓库中采用 MIT License；该许可不覆盖后端二进制、迁移文件、种子数据或下载模板。

## 开发说明

1. 后端代码在本私有仓库中运行于 `http://localhost:8080`
2. 前端代码在相邻 `hh-eap-simulator-community` 仓库中运行于 `http://localhost:3000`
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
