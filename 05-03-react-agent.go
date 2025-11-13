package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/tools"
)

func ReActAgentDemo() {

	ctx := context.Background()

	llm, _ := openai.New(
		openai.WithModel("gpt-4"),
	)

	calculator := tools.Calculator{}

	agentTools := []tools.Tool{
		calculator,
	}

	agent := agents.NewOneShotAgent(
		llm,
		agentTools,
		agents.WithMaxIterations(5),
	)

	executor := agents.NewExecutor(agent)

	mathProblem := "What is 25 * 47 plus the square root of 144"

	result, err := executor.Call(ctx, map[string]any{
		"input": mathProblem,
	})

	if err != nil {
		log.Printf("Error: %v\n", err)
	} else {
		fmt.Println(result["output"])
	}
}
