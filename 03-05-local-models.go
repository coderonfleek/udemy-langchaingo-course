package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/ollama"
)

func UsingLocalModels() {

	ctx := context.Background()

	localModel, err := ollama.New(
		ollama.WithModel("gemma3"),
	)

	if err != nil {
		log.Fatal(err)
	}

	prompt := "Write a poem about fast cars"

	response, err := llms.GenerateFromSinglePrompt(
		ctx,
		localModel,
		prompt,
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(response)
}
