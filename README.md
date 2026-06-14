# Han Eap Simulator - 半导体设备自动化仿真系统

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
# 内部完整构建，前端默认取自相邻的 ../han-eap-simulator-community，
# 并包含当前私有 migrations 数据
./build.sh

# 步骤2: 启动应用（使用编译好的静态文件）
JWT_SECRET='replace-with-at-least-32-random-characters' \
./run.sh
```

#### 开发模式（用于前端调试）

```bash
# 启动开发模式（支持热更新和调试）
JWT_SECRET='development-signing-secret-at-least-32-characters' \
./run.sh dev
```

开发模式下：
- 后端运行在 `http://localhost:8080`
- 前端开发服务器由相邻的 `../han-eap-simulator-community` 仓库运行在 `http://localhost:3000`
- 支持 Vue DevTools 调试
- 代码修改后自动热更新

可在仓库根目录创建不入库的 `config.env`，避免每次启动重复输入本地配置。程序读取优先级为：环境变量 > `config.env` > 程序默认值。

```bash
PORT=8080
DB_PATH=./database/eap.db
JWT_SECRET=development-signing-secret-at-least-32-characters
FRONTEND_DIR=../han-eap-simulator-community
```

新数据库首次打开 Web UI 时会进入初始化页面，请在页面中设置 `admin` 密码。管理员密码不会写入 `config.env`。

### 2. 开发前端

前端源码的唯一开发位置是独立仓库：

```bash
# 进入相邻前端仓库
cd ../han-eap-simulator-community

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
├── han-eap-simulator-community/ # 前端源码唯一开发仓库
└── eap_simulator/            # 私有后端与发行打包仓库
    ├── build.sh              # 从 community 仓库构建内部发行包
    ├── run.sh                # 启动后端及 community 前端开发服务器
    ├── out/                  # 按系统拆分的构建输出目录
    │   ├── han_eap_simulator-linux-v0.2.0-beta-amd64/
    │   │   ├── han_eap_simulator
    │   │   ├── start.sh
    │   │   └── frontend/dist/
    │   ├── han_eap_simulator-windows-v0.2.0-beta-amd64/
    │   │   ├── han_eap_simulator.exe
    │   │   ├── start.bat
    │   │   └── frontend/dist/
    │   └── han_eap_simulator-macos-v0.2.0-beta-amd64/
    │       ├── han_eap_simulator
    │       ├── start.sh
    │       └── frontend/dist/
    └── backend/              # Go后端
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
        └── sml/              # SML相关逻辑
```

私有仓库不再保留前端源码副本；新修改必须提交到 `han-eap-simulator-community`，避免两份源码漂移。

`./build.sh` 默认生成 `linux/amd64`、`windows/amd64`、`macos/amd64` 三套发行目录，目录名格式为 `程序名-系统-v版本号-架构`。因为后端依赖 CGO SQLite/SQLCipher，Windows 交叉编译需要 `x86_64-w64-mingw32-gcc`；在非 macOS 系统构建 macOS 包需要 osxcross，并通过 `MACOS_AMD64_CC` 或 `MACOS_ARM64_CC` 指定编译器。可用 `TARGETS="linux/amd64 linux/arm64 windows/amd64 macos/arm64"` 只构建需要的系统和架构。

macOS 构建依赖：

```bash
# macOS 本机
xcode-select --install

# Linux 交叉编译 macOS
sudo apt-get install -y clang cmake make patch libssl-dev lzma-dev libxml2-dev xar
git clone https://github.com/tpoechtrager/osxcross.git
# 将合法取得的 MacOSX*.sdk.tar.xz 放到 osxcross/tarballs/
cd osxcross && UNATTENDED=1 ./build.sh
export PATH="$PWD/target/bin:$PATH"

cd /path/to/han_eap_simulator
MACOS_AMD64_CC=o64-clang MACOS_ARM64_CC=oa64-clang TARGETS="macos/amd64" ./build.sh
```

## API接口

### 登录接口
```
POST /api/login
Content-Type: application/json

{
  "username": "admin",
  "password": "<password-created-in-first-run-setup>"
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
| `DB_PATH` | SQLite 数据库路径 | 可选 |
| `SEED_PROFILE` | 新数据库初始化数据版本：`community` 只包含 TestVendor/TEST-A/TestModel，`commercial` 额外导入私有厂商机型数据 | 可选，默认 `community` |
| `CORS_ALLOWED_ORIGINS` | 跨域允许来源，逗号分隔 | 独立部署前端时配置 |
| `FRONTEND_DIST_DIR` | 后端托管的前端构建目录 | 可选，默认 `./frontend/dist` |
| `FRONTEND_DIR` | 本地开发/构建使用的前端源码目录 | 可选，默认 `../han-eap-simulator-community` |

已有数据库中的明文密码会在服务启动时升级为 bcrypt 哈希；历史演示用户将被禁用。数据库加密 key 由程序内置，不写入配置文件。

## 公开发行包

当前 `backend/migrations/` 和 `resource/` 含有暂不可公开的数据，不得复制到 public 仓库或公开 Release。公开发行构建默认使用 `backend/migrations-community/`，并固定 `SEED_PROFILE=community`：

```bash
./build-public-release.sh
```

该脚本会拒绝直接使用 `backend/migrations/`，只打包前端产物、后端二进制、空数据库目录和指定的公开迁移文件。在可公开种子准备完成前，不生成可对外下载的完整运行包。

公开前端源码在导出仓库中采用 MIT License；该许可不覆盖后端二进制、迁移文件、种子数据或下载模板。

## 开发说明

1. 后端代码在本私有仓库中运行于 `http://localhost:8080`
2. 前端代码在相邻 `han-eap-simulator-community` 仓库中运行于 `http://localhost:3000`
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
