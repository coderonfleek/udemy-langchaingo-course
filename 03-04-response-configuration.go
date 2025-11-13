package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

func ConfiguringModelResponses() {

	backgroundContext := context.Background()

	llm, err := openai.New()

	if err != nil {
		log.Fatal(err)
	}

	response, err := llms.GenerateFromSinglePrompt(
		backgroundContext,
		llm,
		"Who invented the microphone",
		llms.WithTemperature(0.8),
		llms.WithModel("gpt-4o"),
		llms.WithMaxTokens(200),
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(response)

}
