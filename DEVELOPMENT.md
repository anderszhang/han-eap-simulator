# Han Eap Simulator 本地开发

这个项目采用双仓开发：

- 私有后端仓库：`eap_simulator`
- 前端仓库：`han-eap-simulator-community`

默认目录关系如下：

```text
playground/
├── eap_simulator/
└── han-eap-simulator-community/
```

## 启动方式

在私有后端仓库根目录执行：

```bash
./run.sh dev
```

这会同时启动：

- 后端服务：`http://localhost:8080`
- 前端开发服务器：`http://localhost:3000`

## 构建方式

在私有后端仓库根目录执行：

```bash
./build.sh
```

前端产物会从相邻的 `../han-eap-simulator-community` 仓库构建并复制到私有仓库的 `out/frontend/`。

## 前端单独开发

在前端仓库根目录执行：

```bash
npm ci
npm run dev
npm run build
```

## 本地环境变量

可在私有后端仓库根目录创建不入库的 `config.env`。程序读取优先级为：环境变量 > `config.env` > 程序默认值。

```bash
PORT=8080
DB_PATH=./database/eap.db
JWT_SECRET=development-signing-secret-at-least-32-characters
SEED_PROFILE=commercial
FRONTEND_DIR=../han-eap-simulator-community
```

如果前端仓库不在默认相邻目录，可以通过 `FRONTEND_DIR` 覆盖路径。
新数据库首次打开 Web UI 时会进入 setup 页面，请在页面中设置 `admin` 密码。
数据库加密 key 由程序内置，不写入配置文件。
如果需要验证社区版初始化数据，将 `SEED_PROFILE` 改为 `community`，并使用 `backend/migrations-community/` 构建或启动新库。

## 约定

- 前端修改只提交到 `han-eap-simulator-community`
- 私有仓库不再保留前端源码副本
- `build-public-release.sh` 固定使用社区版 schema 和 `SEED_PROFILE=community`
