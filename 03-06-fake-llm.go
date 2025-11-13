package main

import (
	"context"
	"fmt"

	"github.com/tmc/langchaingo/llms/fake"
)

func UsingFakeLLMs() {

	dummyResponses := []string{
		"How are you doing today?",
		"Hope everything is fine?",
	}

	llm := fake.NewFakeLLM(dummyResponses)

	ctx := context.Background()

	response, _ := llm.Call(ctx, "Hi there")

	fmt.Println(response)

}
