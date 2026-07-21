# Ollama 本地调试入口

这些独立的 `main` 用于从源码启动 Ollama，并测试聊天和向量接口。

## 1. 启动服务

在仓库根目录运行：

```sh
go run ./examples/local/serve
```

服务地址默认是 `http://127.0.0.1:11434`，可以通过 `OLLAMA_HOST` 修改。
源码目录需要已有可用的 native payload；完整构建方式见 `docs/development.md`。

## 2. 下载模型

保持服务运行，在另一个终端下载默认的千问模型：

```sh
go run ./examples/local/pull
```

默认会依次下载用于 Chat 的 `qwen3.5:9b`，以及用于向量的
`qwen3-embedding:0.6b`。

也可以通过参数只下载一个指定模型：

```sh
go run ./examples/local/pull -model qwen3.5:4b
go run ./examples/local/pull -model qwen3-embedding:4b
```

## 3. 测试 Chat

确保聊天模型已经下载，然后另开一个终端运行：

```sh
go run ./examples/local/chat
go run ./examples/local/chat -model qwen3.5:9b -prompt "解释一下什么是向量数据库"
```

## 4. 测试 Embedding

确保向量模型已经下载，然后运行：

```sh
go run ./examples/local/embed
go run ./examples/local/embed -model qwen3-embedding:0.6b "今天天气不错" "The weather is nice today"
```

程序会打印每段文本的向量维度、前 8 个元素，以及前两个向量的余弦相似度。

如需连接其他 Ollama 服务：

```sh
OLLAMA_HOST=http://127.0.0.1:11434 go run ./examples/local/chat
```
