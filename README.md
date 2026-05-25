# 🐝 蜂箱远程监控系统

一个完整的远程蜂箱看管系统，由三个模块组成：

```
y1/
├── bee-agent/        # Python 数据模拟端（模拟蜂箱传感器）
├── bee-service/      # Go 后端服务（接收数据 + MySQL 存储 + REST API）
└── bee-web/          # Vue3 前端（大屏幕实时监控 + 异常报警）
```

---

## 系统架构

```
bee-agent (Python)  --HTTP POST-->  bee-service (Go)  --SQL-->  MySQL
                                       │
                                       │  REST API (轮询)
                                       ▼
                                 bee-web (Vue3)
                              九宫格展示 + 红灯报警
```

---

## 前置依赖

| 工具     | 版本要求 | 说明                          |
|----------|----------|-------------------------------|
| Python   | 3.8+     | 运行 bee-agent                |
| Go       | 1.21+    | 运行 bee-service              |
| Node.js  | 18+      | 运行 bee-web                  |
| MySQL    | 5.7+     | 数据存储（推荐 8.0+）         |

---

## 快速启动（按顺序执行，三个终端）

### 1️⃣ 准备数据库（MySQL）

```sql
-- 创建数据库
CREATE DATABASE bee_hive CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

数据库表会由 bee-service 自动迁移创建（AutoMigrate）。

---

### 2️⃣ 启动 bee-service（Go 后端）

```bash
cd bee-service

# 可选：设置自定义 MySQL 连接
export BEE_MYSQL_DSN="root:your_password@tcp(127.0.0.1:3306)/bee_hive?charset=utf8mb4&parseTime=True&loc=Local"
export BEE_PORT=8080

# 运行
go run main.go
```

后端启动后监听 `http://localhost:8080`。

**API 接口：**

| 方法   | 路径                              | 说明                    |
|--------|-----------------------------------|-------------------------|
| POST   | `/api/hive-data`                  | 接收蜂箱数据上报        |
| GET    | `/api/hive-data/latest`           | 获取所有蜂箱最新数据    |
| GET    | `/api/hive-data/:hive_id/history` | 获取某蜂箱历史数据      |

---

### 3️⃣ 启动 bee-agent（Python 模拟端）

```bash
cd bee-agent

pip install -r requirements.txt
python agent.py
```

启动后会模拟 9 个蜂箱（HIVE-01 ~ HIVE-09），每 3 秒上报一次数据。

**异常模拟：** 约 2% 概率触发温度骤降（模拟蜜蜂逃跑/蜂箱破损），持续 30~60 秒。

---

### 4️⃣ 启动 bee-web（前端大屏）

```bash
cd bee-web

npm install
npm run dev
```

浏览器访问 `http://localhost:5173` 即可看到九宫格监控大屏。

---

## 功能特性

### 实时数据展示
- 🌡️ 温度（°C）— 正常范围 30~38°C
- 💧 湿度（%）— 正常范围 50~80%
- 🍯 产蜜量（kg）— 蜂箱总重量

### 异常报警
- 当某个蜂箱温度骤降时，该卡片 **红色闪烁** + "⚠️ 报警" 徽章
- 顶部状态栏实时统计正常/报警数量

### 自动恢复
- 异常状态持续 30~60 秒后自动恢复正常
- 所有数据持久化到 MySQL，可查询历史

---

## 常见问题

**Q: 后端连接 MySQL 失败？**
A: 检查 MySQL 是否启动，用户名密码是否正确，数据库 `bee_hive` 是否已创建。

**Q: 前端显示"暂无蜂箱数据"？**
A: 确认 bee-agent 和 bee-service 都已启动，检查网络连接是否正常。

**Q: 想增加蜂箱数量？**
A: 修改 `bee-agent/agent.py` 中的 `HIVE_COUNT` 变量。

**Q: 想调整数据上报频率？**
A: 修改 `bee-agent/agent.py` 中的 `SEND_INTERVAL`（单位：秒），前端轮询间隔在 `bee-web/src/App.vue` 的 `POLL_INTERVAL`。
