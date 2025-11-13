package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/tools"
	"github.com/tmc/langchaingo/tools/serpapi"
)

func BrowsingAgents() {

	ctx := context.Background()

	llm, _ := openai.New(
		openai.WithModel("gpt-4"),
	)

	search, err := serpapi.New()

	if err != nil {
		log.Fatal(err)
	}

	agentTools := []tools.Tool{
		search,
	}

	agent := agents.NewOneShotAgent(
		llm,
		agentTools,
		agents.WithMaxIterations(3),
	)

	executor := agents.NewExecutor(agent)

	query := "Who won the Wimbledon women's singles title in 2025"

	result, err := executor.Call(ctx, map[string]any{
		"input": query,
	})

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(result["output"])
}
