package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/tmc/langchaingo/chains"
	"github.com/tmc/langchaingo/llms/openai"
	"github.com/tmc/langchaingo/memory"
)

func ConversationalChainsDemo() {

	ctx := context.Background()

	llm, _ := openai.New(
		openai.WithModel("gpt-4"),
	)

	bufferMemory := memory.NewConversationBuffer()

	conversionChain := chains.NewConversation(llm, bufferMemory)

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("\n💬 You:")

		userInput, err := reader.ReadString('\n')

		if err != nil {
			log.Printf("Error reading input: %v\n", err)
		}

		userInput = strings.TrimSpace(userInput)

		if userInput == "" {
			fmt.Println("⚠️ Please enter a message.")
			continue
		}

		fmt.Print("🤖 Agent: ")
		fmt.Print("thinking...")

		response, err := chains.Run(
			ctx,
			conversionChain,
			userInput,
		)

		//Clear 'thinking...'
		fmt.Print("\r🤖 Agent: ")

		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			continue
		}

		fmt.Println(response)
	}

}
