# EAP Simulator - 半导体设备自动化仿真系统

一个基于 Go + Vue + SQLite 的半导体EAP（Equipment Automation Programming）仿真系统。

## 功能特性

- ✅ 用户登录认证 (默认账号: admin/123456)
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

### 1. 启动后端服务

```bash
# 方法1: 使用启动脚本（推荐）
./start.sh

# 方法2: 直接运行Go服务器
go run main.go
```

服务器启动后会自动打开浏览器访问 `http://localhost:8080`

### 2. 如果遇到静态文件404错误

```bash
# 重新构建前端
cd frontend && npm run build

# 重新构建后端
go build -o eap-simulator .

# 测试静态文件配置
./test-static.sh
```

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
eap_simulator/
├── main.go              # Go后端主程序
├── go.mod              # Go模块配置
├── go.sum              # Go依赖锁定文件
├── eap.db              # SQLite数据库文件（运行后自动生成）
└── frontend/           # Vue前端
    ├── package.json    # 前端依赖配置
    ├── vite.config.js  # Vite构建配置
    ├── index.html      # HTML入口文件
    └── src/
        ├── main.js     # Vue应用入口
        └── components/
            ├── LoginPage.vue     # 登录页面
            └── SuccessPage.vue   # 成功页面
```

## API接口

### 登录接口
```
POST /api/login
Content-Type: application/json

{
  "username": "admin",
  "password": "123456"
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

- 用户名: `admin`
- 密码: `123456`

## 开发说明

1. 后端运行在 `http://localhost:8080`
2. 前端开发服务器运行在 `http://localhost:3000`
3. 生产环境下前端静态文件由Go服务器提供
4. 数据库文件会在首次运行时自动创建并初始化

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