package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/prompts"
)

func ChatPromptTemplates() {

	systemPromptTemplate := prompts.NewSystemMessagePromptTemplate(
		"You're to give your responses in {{.language}}",
		[]string{"language"},
	)

	humanMessageTemplate := prompts.NewHumanMessagePromptTemplate(
		"Translate this: {{.some_phrase}}",
		[]string{"some_phrase"},
	)

	chatPromptTemplate := prompts.NewChatPromptTemplate([]prompts.MessageFormatter{
		systemPromptTemplate,
		humanMessageTemplate,
	})

	formatted_chat_prompt, _ := chatPromptTemplate.Format(map[string]any{
		"language":    "French",
		"some_phrase": "Thank You!",
	})

	//fmt.Println(formatted_chat_prompt)

	ctx := context.Background()

	llm, _ := openai.New()

	response, err := llms.GenerateFromSinglePrompt(ctx, llm, formatted_chat_prompt)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(response)

}
