package run

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/ollama/ollama/api"
	"github.com/spf13/cobra"                     

	"ochar/src/modules/config"
	"ochar/src/modules/dsl"                  
)

func RunRun(cmd *cobra.Command, args []string) error {
	if err := config.SetupViper("."); err != nil {
		return err
	}

	model := config.GetModel()
	if model == "" {
		return fmt.Errorf("no hay modelo configurado en config.json")
	}

	char, err := dsl.LoadAllFromSrc("src")  // o dsl.LoadFromSrc si así se llama la función
	if err != nil {
		return err
	}

	systemPrompt, err := dsl.BuildSystemPrompt(char)
	if err != nil {
		return err
	}

	client, err := api.ClientFromEnvironment()
	if err != nil {
		return err
	}

	ctx := context.Background()
	messages := []api.Message{
		{Role: "system", Content: systemPrompt},
	}

	fmt.Println("Chat iniciado. Escribe 'exit' para salir.")

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("\nTú: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		if input == "" || input == "exit" {
			break
		}

		messages = append(messages, api.Message{Role: "user", Content: input})

		stream := false   // ← declaramos la variable
		req := &api.ChatRequest{
			Model:    model,
			Messages: messages,
			Stream:   &stream,  // ← puntero a bool (obligatorio)
		}

		err = client.Chat(ctx, req, func(resp api.ChatResponse) error {
			fmt.Printf("Personaje: %s\n", resp.Message.Content)
			messages = append(messages, resp.Message)
			return nil
		})
		if err != nil {
			return err
		}
	}

	return nil
}