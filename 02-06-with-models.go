package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/prompts"
)

func PromptsWithModels() {

	simpleTemplate := prompts.NewPromptTemplate(
		"Write a {{.content_type}} about {{.subject}}",
		[]string{"content_type", "subject"},
	)

	templateInput := map[string]any{
		"content_type": "poem",
		"subject":      "cats",
	}

	ctx := context.Background()

	myLLM, _ := openai.New(
		openai.WithModel("gpt-4o"),
	)

	prompt, _ := simpleTemplate.Format(templateInput)

	response, err := llms.GenerateFromSinglePrompt(ctx, myLLM, prompt)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(response)

}
