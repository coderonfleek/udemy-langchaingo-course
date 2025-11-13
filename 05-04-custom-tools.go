package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/tools"
)

type wordCounterTool struct{}

// Name()
// Description()
// Call()

func (wc wordCounterTool) Name() string {
	return "WordCounter"
}

func (wc wordCounterTool) Description() string {
	return "Counts words in text. Input: the text to count"
}

func (wc wordCounterTool) Call(ctx context.Context, input string) (string, error) {

	count := len(strings.Fields(input))

	return fmt.Sprintf("%d", count), nil

}

func UsingCustomTools() {

	ctx := context.Background()

	llm, _ := openai.New()

	//Gather tools
	calculator := tools.Calculator{}
	wordCounter := wordCounterTool{}

	agentTools := []tools.Tool{
		calculator,
		wordCounter,
	}

	//Create Agent
	agent := agents.NewOneShotAgent(llm, agentTools)
	executor := agents.NewExecutor(agent)

	mathPrompt := "Count the words in 'Who let the dogs out' and multiply it by the square root of 4"

	result, _ := executor.Call(ctx, map[string]any{
		"input": mathPrompt,
	})

	fmt.Println(result["output"])

}
