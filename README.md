# task-api

这个仓库现在不是一个让你立刻硬啃的“完整后端项目”，而是一个按步骤学习 Go 后端基础的练习仓库。

如果你现在只有 Go 语法和算法题基础，建议不要直接看 `internal/` 里的分层代码，而是从 `lessons/` 开始，一个阶段一个阶段往上走。

## 学习顺序

### lesson 01: 最基础的 HTTP 服务

路径：`lessons/01-hello-http`

你会学到：
- 什么是 HTTP 服务
- 什么是处理函数
- 如何监听端口
- 如何在浏览器里访问 Go 服务

运行：

```bash
make run-lesson-1
```

访问：

```bash
curl http://localhost:8080/
```

### lesson 02: 路由和查询参数

路径：`lessons/02-routes`

你会学到：
- 一个服务里如何注册多个路由
- 如何判断 HTTP 方法
- 如何读取 URL 查询参数

运行：

```bash
make run-lesson-2
```

访问：

```bash
curl http://localhost:8080/health
curl 'http://localhost:8080/hello?name=tom'
```

### lesson 03: 返回 JSON

路径：`lessons/03-json-api`

你会学到：
- 后端为什么经常返回 JSON
- 如何把 Go 结构体编码成 JSON
- 如何从请求体里读取 JSON

运行：

```bash
make run-lesson-3
```

访问：

```bash
curl http://localhost:8080/health
curl -X POST http://localhost:8080/echo \
  -H 'Content-Type: application/json' \
  -d '{"message":"hello json"}'
```

### lesson 04: 单文件任务 API

路径：`lessons/04-task-api-singlefile`

你会学到：
- 一个最小可用 REST API 长什么样
- 如何处理 `GET`、`POST`、`PATCH`
- 如何把数据先存在内存里
- 为什么后面需要数据库

运行：

```bash
make run-lesson-4
```

访问：

```bash
curl http://localhost:8080/health
curl http://localhost:8080/tasks
curl -X POST http://localhost:8080/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"learn net/http"}'
curl -X PATCH http://localhost:8080/tasks/1/done
```

### final: 分层版本

路径：`cmd/server` 和 `internal/`

这一部分不是你现在第一优先级要掌握的内容。它的作用是让你在学完前面 4 个 lesson 后，开始接触更接近真实项目的写法。

你会看到这些概念：
- `handler`：处理 HTTP 请求
- `service`：处理业务逻辑
- `repository`：处理数据存取
- `config`：读取配置
- `Dockerfile`：准备部署

运行：

```bash
make run-final
```

## 你现在应该怎么学

建议顺序：

1. 先跑 `lesson 01`，理解 `http.HandleFunc` 和 `ListenAndServe`
2. 再跑 `lesson 02`，理解路由、方法、查询参数
3. 再跑 `lesson 03`，理解 JSON 编解码
4. 再跑 `lesson 04`，理解一个最小 API 的完整流程
5. 最后再回头看 `internal/` 里的分层结构

不要急着学数据库、Gin、JWT、Docker、Redis。你现在最需要的不是扩展技术栈，而是先把最基础的 HTTP 请求处理流程真正搞懂。

## 辅助说明

可以配合阅读：`docs/backend-basics.md`

## 校验

```bash
make test
```
