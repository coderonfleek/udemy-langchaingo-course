package main

import (
	"fmt"

	"github.com/tmc/langchaingo/prompts"
)

func PartialVariablesInPrompts() {

	templateWithPartials := prompts.PromptTemplate{
		Template:       "I want the {{company_name}} financial breakdown from {{date}}",
		InputVariables: []string{"company_name"},
		/* PartialVariables: map[string]any{
			"date": func() string {
				return time.Now().Format("2006-01-02")
			},
		}, */
		TemplateFormat: prompts.TemplateFormatJinja2,
	}

	// Along the line....
	templateWithPartials.PartialVariables = map[string]any{
		"date": "2025-11-25",
	}

	formatted_template, _ := templateWithPartials.Format(map[string]any{
		"company_name": "FZ Pharmaceuticals",
	})

	fmt.Println(formatted_template)

}
