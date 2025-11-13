package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

func UsingChatModels() {

	backgroundContext := context.Background()

	llm, err := openai.New()

	if err != nil {
		log.Fatal(err)
	}

	response, err := llms.GenerateFromSinglePrompt(
		backgroundContext,
		llm,
		"Who invented the microphone",
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(response)

}
