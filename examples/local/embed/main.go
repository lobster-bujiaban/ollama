package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math"
	"os/signal"
	"syscall"

	"github.com/ollama/ollama/api"
)

func main() {
	model := flag.String("model", "nomic-embed-text", "向量模型名称")
	flag.Parse()

	texts := flag.Args()
	if len(texts) == 0 {
		texts = []string{
			"Ollama 可以在本地运行大语言模型。",
			"Ollama supports running large language models locally.",
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client, err := api.ClientFromEnvironment()
	if err != nil {
		log.Fatal(err)
	}

	resp, err := client.Embed(ctx, &api.EmbedRequest{
		Model: *model,
		Input: texts,
	})
	if err != nil {
		log.Fatal(err)
	}

	for i, vector := range resp.Embeddings {
		fmt.Printf("[%d] %q\n", i, texts[i])
		fmt.Printf("    dimensions: %d\n", len(vector))
		fmt.Printf("    preview: %v\n", preview(vector, 8))
	}

	if len(resp.Embeddings) >= 2 {
		similarity, err := cosineSimilarity(resp.Embeddings[0], resp.Embeddings[1])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("cosine similarity: %.6f\n", similarity)
	}
}

func preview(vector []float32, limit int) []float32 {
	if len(vector) <= limit {
		return vector
	}
	return vector[:limit]
}

func cosineSimilarity(a, b []float32) (float64, error) {
	if len(a) == 0 || len(a) != len(b) {
		return 0, fmt.Errorf("向量维度不一致: %d != %d", len(a), len(b))
	}

	var dot, normA, normB float64
	for i := range a {
		x := float64(a[i])
		y := float64(b[i])
		dot += x * y
		normA += x * x
		normB += y * y
	}

	if normA == 0 || normB == 0 {
		return 0, fmt.Errorf("不能计算零向量的余弦相似度")
	}

	return dot / (math.Sqrt(normA) * math.Sqrt(normB)), nil
}
