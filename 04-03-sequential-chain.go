package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/prompts"
)

/*

 - Synopsis Chain: take a "topic" and generate a "story"
 - Character Chain: take our "story" and extract the main "character"
 - Backstory Chain: take the "character" and build a "backstory"

 "topic" -> SynopsisChain -> story -> CharacterChain -> character -> BackstoryChain -> backstory

*/

func SequentialChainsDemo() {

	ctx := context.Background()

	llm, _ := openai.New(
		openai.WithModel("gpt-4o"),
	)

	//Synopsis Chain
	synopsisTemplate := `
		Create a short story synopsis about {{.input}}
		Synopsis:
	`

	synopsisPrompt := prompts.NewPromptTemplate(
		synopsisTemplate,
		[]string{"input"},
	)

	synopsisChain := chains.NewLLMChain(llm, synopsisPrompt)

	//Character Chain
	characterTemplate := `
		Based on this story synopsis, identify and describe the main character.
		Synopsis: {{.input}}
		Main Character:
	`

	characterPrompt := prompts.NewPromptTemplate(
		characterTemplate,
		[]string{"input"},
	)

	characterChain := chains.NewLLMChain(llm, characterPrompt)

	//Backstory Chain
	backstoryTemplate := `
		Create a detailed backstory for this character.
		Character description: {{.input}}
		Backstory:
	`

	backstoryPrompt := prompts.NewPromptTemplate(
		backstoryTemplate,
		[]string{"input"},
	)

	backstoryChain := chains.NewLLMChain(llm, backstoryPrompt)

	sequentialChain, err := chains.NewSimpleSequentialChain(
		[]chains.Chain{synopsisChain, characterChain, backstoryChain},
	)

	if err != nil {
		log.Fatal("NewSequentialChainErr", err)
	}

	result, err := chains.Run(
		ctx,
		sequentialChain,
		"A space explorer discovering a new planet",
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(result)

}
