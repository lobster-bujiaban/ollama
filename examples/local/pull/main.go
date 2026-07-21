package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os/signal"
	"syscall"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/format"
)

func main() {
	model := flag.String("model", "", "只下载指定的模型；不设置时下载默认的千问模型")
	flag.Parse()

	models := []string{
		"qwen3.5:9b",           // Chat
		"qwen3-embedding:0.6b", // Embedding
	}
	if *model != "" {
		models = []string{*model}
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client, err := api.ClientFromEnvironment()
	if err != nil {
		log.Fatal(err)
	}

	for _, model := range models {
		if err := pullModel(ctx, client, model); err != nil {
			log.Fatalf("下载模型 %q 失败: %v", model, err)
		}
	}
}

func pullModel(ctx context.Context, client *api.Client, model string) error {
	fmt.Printf("开始下载模型 %q\n", model)

	stream := true
	lastStatus := ""
	printingProgress := false

	err := client.Pull(ctx, &api.PullRequest{
		Model:  model,
		Stream: &stream,
	}, func(resp api.ProgressResponse) error {
		if resp.Total > 0 {
			percent := float64(resp.Completed) / float64(resp.Total) * 100
			fmt.Printf("\r%-24s %6.2f%%  %s/%s", resp.Status, percent,
				format.HumanBytes(resp.Completed), format.HumanBytes(resp.Total))
			printingProgress = true
			return nil
		}

		if resp.Status != "" && resp.Status != lastStatus {
			if printingProgress {
				fmt.Println()
				printingProgress = false
			}
			fmt.Println(resp.Status)
			lastStatus = resp.Status
		}
		return nil
	})
	if printingProgress {
		fmt.Println()
	}
	if err != nil {
		return err
	}

	fmt.Printf("模型 %q 下载完成\n\n", model)
	return nil
}
