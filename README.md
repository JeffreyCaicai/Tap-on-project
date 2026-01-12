# TapOn NFC Engagement Platform

户外 NFC 互动抽奖平台，支持 **线下触达 → 线上互动 → 奖励转化 → 数据沉淀**。

## 技术栈

- **后端**: Golang (Gin) + PostgreSQL
- **前端**: Vue.js 3 + Vite
- **部署**: Docker + Docker Compose

## 快速开始

### 使用 Docker Compose（推荐）

```bash
# 启动所有服务
docker-compose up -d

# 访问
# 前端: http://localhost:3000
# 后端 API: http://localhost:8080/api
# 管理后台: http://localhost:3000/admin
```

### 本地开发

**后端**
```bash
cd backend
go mod tidy
export DATABASE_URL="postgres://tapon:tapon123@localhost:5432/tapon?sslmode=disable"
go run main.go
```

**前端**
```bash
cd frontend
npm install
npm run dev
```

## 项目结构

```
├── backend/          # Golang 后端
│   ├── main.go       # 入口
│   ├── handlers/     # API 处理器
│   ├── models/       # 数据模型
│   ├── db/           # 数据库
│   └── config/       # 配置
├── frontend/         # Vue.js 前端
│   ├── src/views/    # 页面组件
│   └── src/api/      # API 封装
└── docker-compose.yml
```

## API 端点

| 模块 | 端点 | 说明 |
|------|------|------|
| NFC | `POST /api/nfc/validate` | NFC 校验 |
| User | `POST /api/user/login` | 登录/注册 |
| Campaign | `GET /api/campaign/active` | 获取活动 |
| Campaign | `POST /api/campaign/participate` | 参与抽奖 |
| Reward | `GET /api/reward/my` | 我的奖励 |
| Admin | `GET /api/admin/stats` | 数据统计 |

## 功能特性

- ✅ NFC 会话校验（5分钟有效期）
- ✅ 手机号登录/自动注册
- ✅ 转盘抽奖动画
- ✅ 每日次数限制
- ✅ 中奖概率控制
- ✅ 库存实时管理
- ✅ 奖励领取（实物/数字）
- ✅ 管理后台数据报表
