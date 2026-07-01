# Event Log System

一个轻量级全栈事件日志系统 MVP，提供 REST API 与 Web 界面，用于创建、查看和按类型筛选事件。

## 技术栈


| 层级  | 技术                                           |
| --- | -------------------------------------------- |
| 后端  | Go + [Gin](https://github.com/gin-gonic/gin) |
| 前端  | Vue 3（CDN，无构建工具）                             |
| 存储  | 内存（进程重启后数据清空）                                |


## 功能

- 创建事件（`POST /events`）
- 查询全部事件（`GET /events`）
- 按类型筛选（`GET /events?type=...`）
- Web 端事件列表展示（时间、类型、消息）
- Web 端类型下拉筛选
- Web 端新建事件表单

## 项目结构

```
.
├── main.go                  # Gin 入口：API + 静态文件托管
├── internal/
│   ├── model/event.go       # Event 数据模型
│   └── store/memory.go      # 线程安全内存存储
└── static/
    └── index.html           # Vue3 单页前端
```

## 快速开始

**环境要求**：Go 1.21+

```bash
# 安装依赖
go mod tidy

# 启动服务（默认端口 8080）
go run . 

# 或者 windows 下使用
go build -o eventlog.exe
终端执行 这个 eventlog.exe
```

浏览器访问 [http://localhost:8080](http://localhost:8080) 即可使用 Web 界面。

## API 说明

### 数据结构

```json
{
  "id": "evt_001",
  "timestamp": "2024-01-15T14:30:00Z",
  "type": "user_action",
  "source": "web_client",
  "message": "User clicked submit button"
}
```


| 字段          | 说明                         |
| ----------- | -------------------------- |
| `id`        | 事件 ID，服务端自动生成（如 `evt_001`） |
| `timestamp` | UTC 时间戳，服务端自动生成            |
| `type`      | 事件类型，见下方枚举                 |
| `source`    | 事件来源                       |
| `message`   | 事件描述                       |


**type 枚举**：`user_action` | `system` | `error` | `info`

---

### POST /events

创建一条新事件。

**请求体**（`id` 与 `timestamp` 由服务端生成，无需传入）：

```json
{
  "type": "user_action",
  "source": "web_client",
  "message": "User clicked submit button"
}
```


| 字段        | 必填  | 说明                                        |
| --------- | --- | ----------------------------------------- |
| `type`    | 是   | 四选一：`user_action`、`system`、`error`、`info` |
| `message` | 是   | 非空字符串                                     |
| `source`  | 否   | 默认 `web_client`                           |


**响应**：`201 Created`，返回完整 Event 对象。

**示例**：

```bash
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{"type":"user_action","source":"web_client","message":"User clicked submit button"}'
```

---

### GET /events

返回事件列表，按时间倒序排列。

**查询参数**：


| 参数     | 必填  | 说明                     |
| ------ | --- | ---------------------- |
| `type` | 否   | 按类型筛选，值为上述四种之一；不传则返回全部 |


**响应**：`200 OK`，Event 数组。

**示例**：

```bash
# 全部事件
curl http://localhost:8080/events

# 仅 error 类型
curl "http://localhost:8080/events?type=error"
```

## Web 界面

访问根路径 `/` 即可打开前端页面，包含：

1. **新建事件表单** — 选择类型、填写来源与消息，提交后调用 `POST /events`
2. **事件列表** — 展示 timestamp、type、message
3. **类型筛选** — 下拉选择后调用 `GET /events?type=...` 刷新列表

前端与 API 同源部署，无需额外 CORS 配置。

## 说明

- 数据存储在进程内存中，**重启服务后数据会丢失**
- 后端仅依赖 Gin；前端通过 CDN 加载 Vue 3，无需 npm 或构建步骤

