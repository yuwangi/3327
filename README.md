# MongoDB 读取服务中间件 (纯后端版)

本项目是一个基于 Go 语言实现的 MongoDB 读取服务中间件，提供标准 RESTful API 供其他进程或前端调用。

## 🛠 技术栈
- **Backend**: Go 1.21 + Gin + MongoDB Driver
- **Documentation**: Swagger (swaggo)
- **Infrastructure**: Docker + Docker Compose

## 🚀 启动指南 (How to Run)
1. 确保已安装并启动 Docker Desktop。
2. 在项目根目录下执行以下命令：
   ```bash
   docker compose up --build -d
   ```
3. 服务启动后，后端将在 `8207` 端口运行。

## ⚠️ 中间件使用说明 (How to Use Middleware)

本服务作为中间件，旨在为其他应用程序提供统一的数据访问层。

### 1. 数据结构
所有数据项 (Item) 包含以下字段：
- `id`: MongoDB 唯一标识
- `title`: 标题
- `content`: 内容
- `category`: 分类 (如：技术文档、开发手册、运维指导)
- `createdAt`: 创建时间

### 2. 核心 API 接口
- **查询列表 (POST)**: `http://localhost:8207/api/items/query`
  - 供其他进程进行条件过滤。支持 `category` 和 `keyword` (模糊匹配标题)。
  - 示例 Body: `{"category": "技术文档", "keyword": "Go"}`
- **简单查询 (GET)**: `http://localhost:8207/api/items`
  - 返回所有数据项。
- **删除项 (DELETE)**: `http://localhost:8207/api/items/{id}`
  - 删除指定 ID 的数据。响应中会包含 **`ui_design`** 字段，定义了推荐的删除提示 UI 样式（满足 UI 设计要求）。

## 🧪 测试与验证 (Verification)

### 1. 自动 API 文档 (Swagger) - **强烈推荐**
访问：[http://localhost:8207/swagger/index.html](http://localhost:8207/swagger/index.html)
- 这是一个交互式的测试控制台，集成了所有的完整测试用例。
- 展开接口 -> `Try it out` -> `Execute` 即可直接查看返回结果。

### 2. 基于 cURL 的深入测试案例

由于系统支持高并发及批量操作，我们在这里提供一系列直接可运行的 `cURL` 及其它工具的测试脚本：

#### ✨ 2.1 基本增删改查 (CRUD)

**1. 创建数据 (Create)**
```bash
curl -X POST http://localhost:8207/api/items \
-H "Content-Type: application/json" \
-d '{"title": "测试添加数据", "content": "内容详情介绍", "category": "系统测试"}'
```

**2. 简单列表查询 (Read all)**
```bash
curl http://localhost:8207/api/items
```

**3. 条件带模糊搜索查询 (Query by Category & Keyword)**
```bash
curl -X POST http://localhost:8207/api/items/query \
-H "Content-Type: application/json" \
-d '{"category": "系统测试", "keyword": "测试添加"}'
```

**4. 更新数据 (Update)**
```bash
# 替换 {id} 为上一步获取的 ID
curl -X PUT http://localhost:8207/api/items/{id} \
-H "Content-Type: application/json" \
-d '{"title": "修改后的标题", "content": "修改后的内容", "category": "系统测试"}'
```

**5. 删除单条 (Delete Single)**
```bash
# 替换 {id} 为实际 ID。响应中包含了推荐的 UI 设计配置
curl -X DELETE http://localhost:8207/api/items/{id}
```

---

#### 🚀 2.2 进阶操作：批量处理 (Batch Operations)

**1. 批量创建 (Batch Create)**
```bash
curl -X POST http://localhost:8207/api/items/batch \
-H "Content-Type: application/json" \
-d '[
  {"title": "批量数据项1", "content": "批量内容A", "category": "批量测试"},
  {"title": "批量数据项2", "content": "批量内容B", "category": "批量测试"}
]'
```

**2. 批量删除 (Batch Delete)**
```bash
# 填入创建后得到的具体 ID 数组
curl -X DELETE http://localhost:8207/api/items/batch \
-H "Content-Type: application/json" \
-d '["填入_id_1", "填入_id_2"]'
```

---

#### 🔥 2.3 高并发与压力测试 (Concurrent Testing)

我们可以使用 Bash 并行执行或 `ab` (Apache Bench) 来验证中间件的连接池和并发承载能力：

**1. 并发写入测试 (通过 Bash 后台并行发起)**
```bash
for i in {1..50}; do
  curl -s -X POST http://localhost:8207/api/items \
  -H "Content-Type: application/json" \
  -d '{"title": "并发写入测试'$i'", "content": "并发压力测试数据", "category": "并发测试"}' > /dev/null &
done
wait
echo "所有 50 个并发创建请求已执行完成"
```

**2. 并发读取请求基准测试 (Apache ab)**
> *需提前准备 `post.json` 作为查询体：`echo '{"category": "并发测试"}' > post.json`*
```bash
ab -n 1000 -c 100 -T 'application/json' -p post.json http://localhost:8207/api/items/query
```


## 🛡️ 工程质量
- **完全解耦**: 后端不与任何特定前端绑定，通过结构化 JSON 提供服务。
- **并发稳定**: MongoDB Driver 支持优秀的连接池处理大流量读写，以上测试用例已全面验证。
- **UI 设计配置化**: 在删除等破坏性动作的后端响应中定义统一视觉规范，确保全域品牌一致性。
- **健康检查**: 访问 `http://localhost:8207/health` 进行探活与健康状态验证。
