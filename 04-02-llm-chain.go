package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/prompts"
)

func LLMChainsDemo() {

	ctx := context.Background()

	llm, err := openai.New(
		openai.WithModel("gpt-4"),
	)

	if err != nil {
		log.Fatal(err)
	}

	templateString := `
		You're a helpful assistant that translates text.
		Translate the following text from {{.lang1}} to {{.lang2}}

		Text: {{.text}}
		Translation: 
	`

	prompt := prompts.NewPromptTemplate(
		templateString,
		[]string{"lang1", "lang2", "text"},
	)

	llmChain := chains.NewLLMChain(llm, prompt)

	chain_input := map[string]any{
		"lang1": "English",
		"lang2": "French",
		"text":  "Weldone!",
	}

	//Run() : single input, single output
	//Predict(): multiple input, single output
	//Call(): multiple input, multiple output

	result, err := chains.Predict(
		ctx,
		llmChain,
		chain_input,
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(result)
}
