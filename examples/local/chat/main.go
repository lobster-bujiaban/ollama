package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os/signal"
	"syscall"

	"github.com/ollama/ollama/api"
)

func main() {
	model := flag.String("model", "llama3.2", "聊天模型名称")
	prompt := flag.String("prompt", "用一句话介绍 Ollama。", "发送给模型的问题")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client, err := api.ClientFromEnvironment()
	if err != nil {
		log.Fatal(err)
	}

	stream := true
	req := &api.ChatRequest{
		Model: *model,
		Messages: []api.Message{
			{Role: "system", Content: "请用简洁、准确的中文回答。"},
			{Role: "user", Content: *prompt},
		},
		Stream: &stream,
	}

	err = client.Chat(ctx, req, func(resp api.ChatResponse) error {
		fmt.Print(resp.Message.Content)
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println()
}
