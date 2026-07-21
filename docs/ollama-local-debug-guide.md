# Ollama 本地源码调试踩坑指南：从 go build 到真正跑通模型推理

![Ollama 本地源码调试踩坑指南封面](images/ollama-local-debug-cover.png)

最近我在本地调试 Ollama 源码，目标很简单：不是只安装一个现成的 Ollama，而是从源码把服务跑起来，能够看到模型、调用 API，并真正完成一次本地推理。

过程看起来不复杂，但实际踩了几个很典型的坑：`go build` 成功不代表推理能跑，`/api/tags` 能看到模型也不代表 `/api/generate` 可以工作，macOS 上还会遇到 CMake、MLX Metal、`llama.cpp` 下载和兼容补丁问题。

这篇文章把完整过程整理下来，适合第一次从源码调试 Ollama 的同学参考。

## 一、先明确：Ollama 源码调试分两层

Ollama 本地源码调试时，要区分两个部分：

- Go 主程序：负责 API、模型管理、调度、服务入口等。
- Native 推理引擎：主要是 `llama-server`，负责真正加载 GGUF 模型并执行推理。

所以只执行：

```sh
go build .
```

只能说明 Go 主程序能编译成功。它不一定已经具备完整推理能力。

我一开始执行 `go build .` 后，只看到一个 macOS 链接器警告：

```text
ld: warning: ignoring duplicate libraries: '-lc++'
```

这个警告可以先忽略。它只是提示重复链接了 `-lc++`，不影响 Go 二进制生成。

真正的问题出现在调用推理接口时。

## 二、服务能启动，模型也能看到，但生成失败

源码目录下启动服务：

```sh
./ollama serve
```

另开一个终端查看模型列表：

```sh
curl http://127.0.0.1:11434/api/tags
```

返回类似：

```json
{
  "models": [
    {
      "name": "llama3.2:latest",
      "model": "llama3.2:latest",
      "details": {
        "format": "gguf",
        "family": "llama",
        "parameter_size": "3.2B",
        "quantization_level": "Q4_K_M"
      }
    }
  ]
}
```

这说明 Ollama 服务和模型目录是通的。

但是调用生成接口：

```sh
curl http://127.0.0.1:11434/api/generate \
  -d '{"model":"llama3.2","prompt":"hello","stream":false}'
```

可能会报：

```text
error starting llama-server: llama-server binary not found
```

这个错误非常关键。它说明模型不是问题，API 也不是问题，而是源码构建出来的运行时 payload 不完整，缺少 `llama-server`。

## 三、为什么 `/api/tags` 能成功，`/api/generate` 却失败

这两个接口依赖的东西不一样：

- `/api/tags`：只需要读取本地模型 manifest，列出模型信息。
- `/api/generate`：需要启动 `llama-server`，加载模型并执行推理。

所以 `/api/tags` 成功只能说明模型清单正常，不能证明推理链路已经完整。

如果本地只有 Go 二进制，没有 native payload，就会出现：

```text
llama-server binary not found
```

解决方式是完整构建 Ollama 的 native runtime。

## 四、正确的源码构建方式

从 Ollama 仓库根目录执行：

```sh
cd /Users/chiyi/Desktop/youth/ai/source-code/ollama
cmake -B build .
cmake --build build --parallel 8
```

构建完成后，关键产物应该在：

```text
build/lib/ollama/llama-server
build/lib/ollama/llama-quantize
```

可以检查：

```sh
ls build/lib/ollama/llama-server
```

然后重新启动服务：

```sh
./ollama serve
```

再测试生成：

```sh
curl http://127.0.0.1:11434/api/generate \
  -d '{"model":"llama3.2","prompt":"hello","stream":false}'
```

成功时会返回：

```json
{
  "model": "llama3.2",
  "response": "Hello! It's nice to meet you...",
  "done": true
}
```

看到 `"done": true`，才说明本地推理链路真正跑通了。

## 五、第一个坑：没有安装 CMake

如果执行：

```sh
cmake -B build .
```

出现：

```text
zsh: command not found: cmake
```

说明本机没有安装 CMake。

macOS 可以用 Homebrew 安装：

```sh
brew install cmake
```

如果 Homebrew 卡在：

```text
==> Auto-updating Homebrew...
```

可以先等一会儿。如果长时间不动，可以取消后跳过自动更新：

```sh
HOMEBREW_NO_AUTO_UPDATE=1 brew install cmake
```

装好后确认：

```sh
cmake --version
```

## 六、第二个坑：在模型目录里执行 CMake

我一开始在模型目录执行了：

```sh
cmake -B build .
```

结果报：

```text
The source directory "/Users/chiyi/.ollama/models" does not appear to contain CMakeLists.txt.
```

原因很简单：当前目录是模型目录，不是源码目录。

正确做法是先回到 Ollama 源码根目录：

```sh
cd /Users/chiyi/Desktop/youth/ai/source-code/ollama
ls CMakeLists.txt
```

确认能看到 `CMakeLists.txt` 后，再执行：

```sh
cmake -B build .
```

一句话总结：模型目录只放模型，构建命令必须在源码目录执行。

## 七、第三个坑：macOS arm64 默认启用 MLX Metal

在 Apple Silicon 机器上，直接执行：

```sh
cmake -B build .
```

可能会遇到：

```text
MLX Metal requires Xcode's Metal toolchain.
Install Xcode, run `sudo xcode-select -s /Applications/Xcode.app/Contents/Developer`,
then install the Metal toolchain with `xcodebuild -downloadComponent MetalToolchain`.
```

这是因为 macOS arm64 默认会尝试构建 MLX Metal 后端。

如果你只是运行 GGUF 模型，比如 `llama3.2`、`qwen2.5:7b`、`qwen3:8b`，并不一定需要 MLX。

可以先关闭 MLX：

```sh
cmake -B build . -DOLLAMA_MLX_BACKENDS=""
cmake --build build --parallel 8
```

什么时候需要 MLX？

- 如果模型是 GGUF 格式：通常不需要 MLX，走 `llama-server` / GGML。
- 如果模型是 safetensors / HuggingFace 原始权重：才可能需要 MLX。

比如 Ollama pull 下来的 Qwen、Llama、DeepSeek 大多是 GGUF 路线，先关闭 MLX 跑通最省事。

## 八、第四个坑：`llama.cpp` 下载卡住

构建时可能卡在：

```text
Performing download step (git clone) for 'ollama-llama-cpp-source'
Cloning into 'llama_cpp-src'...
```

这是 CMake 在从 GitHub 下载 Ollama 锁定版本的 `llama.cpp`。

如果网络慢，这一步会很久。可以先检查 GitHub 是否能访问：

```sh
git ls-remote https://github.com/ggml-org/llama.cpp.git HEAD
```

如果能访问，但 CMake 下载仍然不稳定，可以手动 clone。

先查看 Ollama 当前锁定的 llama.cpp 版本：

```sh
cat LLAMA_CPP_VERSION
```

比如输出：

```text
b9888
```

然后手动下载：

```sh
mkdir -p build/_deps
git clone https://github.com/ggml-org/llama.cpp.git build/_deps/llama_cpp-src
cd build/_deps/llama_cpp-src
git checkout b9888
cd /Users/chiyi/Desktop/youth/ai/source-code/ollama
```

再配置 CMake 使用这个本地源码：

```sh
cmake -B build . \
  -DOLLAMA_MLX_BACKENDS="" \
  -DFETCHCONTENT_SOURCE_DIR_LLAMA_CPP=/Users/chiyi/Desktop/youth/ai/source-code/ollama/build/_deps/llama_cpp-src
```

然后继续编译：

```sh
cmake --build build --parallel 8
```

## 九、第五个坑：手动 clone 后忘记打 compat patch

如果你手动指定了：

```sh
-DFETCHCONTENT_SOURCE_DIR_LLAMA_CPP=...
```

CMake 会把这个目录当成开发者自己提供的 `llama.cpp` 源码。这样可能跳过 Ollama 自动下载阶段里的 patch 流程。

构建时就可能出现类似错误：

```text
laguna.cpp:3:6: error: use of undeclared identifier 'llama_model_laguna'
```

原因是 `llama.cpp` 版本虽然对，但 Ollama 的兼容补丁没有打进去。

修复方式是在 `llama.cpp` 源码目录手动执行补丁脚本：

```sh
cd /Users/chiyi/Desktop/youth/ai/source-code/ollama/build/_deps/llama_cpp-src
cmake -DPATCH_DIR=/Users/chiyi/Desktop/youth/ai/source-code/ollama/llama/compat \
  -P /Users/chiyi/Desktop/youth/ai/source-code/ollama/llama/compat/apply-patch.cmake
```

看到类似：

```text
llama/compat: applied ...
```

再回到 Ollama 根目录继续：

```sh
cd /Users/chiyi/Desktop/youth/ai/source-code/ollama
cmake --build build --parallel 8
```

最后成功时会看到：

```text
-- Installing: .../build/lib/ollama/llama-server
-- Installing: .../build/lib/ollama/llama-quantize
[100%] Built target ollama-local
```

## 十、如何测试千问模型

现在推理链路已经通了，换模型就很简单。

拉取 Qwen2.5 7B：

```sh
./ollama pull qwen2.5:7b
```

或者 Qwen3 8B：

```sh
./ollama pull qwen3:8b
```

查看模型：

```sh
curl http://127.0.0.1:11434/api/tags
```

测试生成：

```sh
curl http://127.0.0.1:11434/api/generate \
  -d '{"model":"qwen2.5:7b","prompt":"你好，介绍一下你自己","stream":false}'
```

聊天接口测试：

```sh
curl http://127.0.0.1:11434/api/chat \
  -d '{
    "model":"qwen2.5:7b",
    "messages":[
      {"role":"user","content":"用三句话解释什么是大模型"}
    ],
    "stream":false
  }'
```

如果机器内存不大，可以先试更小的模型：

```sh
./ollama pull qwen2.5:3b
./ollama pull qwen3:4b
```

## 十一、常用本地模型推荐

如果主要做中文聊天和通用问答：

```sh
./ollama pull qwen2.5:7b
./ollama pull qwen3:8b
```

如果主要做推理、数学、代码分析：

```sh
./ollama pull deepseek-r1:8b
```

如果想要轻量、快速、适合演示：

```sh
./ollama pull qwen2.5:3b
./ollama pull qwen3:4b
./ollama pull gemma3:4b
```

如果要做知识库、RAG、语义检索，需要 embedding 模型：

```sh
./ollama pull qwen3-embedding:0.6b
./ollama pull nomic-embed-text
```

注意：embedding 模型不是聊天模型，不能用 `/api/generate` 测试。

应该用：

```sh
curl http://127.0.0.1:11434/api/embed \
  -d '{
    "model": "qwen3-embedding:0.6b",
    "input": "今天天气很好，适合出去散步。"
  }'
```

或者批量测试：

```sh
curl http://127.0.0.1:11434/api/embed \
  -d '{
    "model":"qwen3-embedding:0.6b",
    "input":["猫在沙发上睡觉","一只猫正在休息","今天股票上涨"]
  }'
```

返回的是向量数组。语义相近的句子，向量距离通常更近。

一个典型 RAG 流程是：

1. 文档切块。
2. 每个文档块调用 `/api/embed` 生成向量。
3. 向量存入 Chroma、Milvus、FAISS、pgvector 等向量库。
4. 用户问题也生成向量。
5. 检索最相似的文档块。
6. 把文档块和问题一起交给 Qwen 或 DeepSeek 回答。

## 十二、语音识别怎么做

如果需求是语音识别，也就是 ASR，我不建议一开始就塞进 Ollama。

更常见、更稳定的本地方案是：

- `whisper.cpp`
- `faster-whisper`
- `FunASR`

推荐架构是：

```text
麦克风/音频文件
  -> Whisper 或 FunASR 做语音识别
  -> 得到文本
  -> 文本交给 Ollama 本地大模型处理
  -> 输出总结、问答、结构化结果
```

也就是说，Ollama 负责大模型理解和生成，语音识别交给专门的 ASR 模型。

## 十三、源码调试时从哪里打断点

如果你要调试 Go 代码，可以用 Delve：

```sh
dlv exec ./ollama -- serve
```

常见入口：

- API 路由和请求处理：`server/routes.go`
- 推理服务启动和调用：`llm/llama_server.go`
- 调度和模型加载：`server/sched.go`
- 模型列表和缓存：`server/model_list_cache.go`

如果只是快速看请求链路，可以先在 generate handler 附近打断点。

## 十四、最终成功标志

一次完整成功应该满足这几件事：

1. `cmake --build build --parallel 8` 成功。
2. 存在 `build/lib/ollama/llama-server`。
3. `./ollama serve` 正常启动。
4. `/api/tags` 能看到模型。
5. `/api/generate` 能返回 `"done": true`。

最终测试命令：

```sh
curl http://127.0.0.1:11434/api/generate \
  -d '{"model":"llama3.2","prompt":"hello","stream":false}'
```

成功返回：

```json
{
  "response": "Hello! It's nice to meet you...",
  "done": true
}
```

这时才算从源码真正跑通 Ollama，而不只是“编译了一个 Go 程序”。

## 总结

这次 Ollama 源码调试最大的收获是：不要把 `go build` 成功、服务启动成功、模型列表可见、模型推理成功混为一谈。

它们分别代表不同层次：

- `go build .`：Go 主程序能编译。
- `./ollama serve`：服务能启动。
- `/api/tags`：模型清单能读取。
- `/api/generate`：native 推理链路真正可用。

如果你遇到 `llama-server binary not found`，重点不是模型，而是 native payload 没构建出来。

如果你在 Apple Silicon 上遇到 MLX Metal 报错，先判断自己是不是只跑 GGUF。如果是，可以先用：

```sh
cmake -B build . -DOLLAMA_MLX_BACKENDS=""
```

先把基础推理跑通。

等主链路通了，再去折腾 MLX、safetensors、语音识别、RAG 和更复杂的模型组合，会轻松很多。
