package build

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"ochar/src/modules/config"
	"ochar/src/modules/dsl"
)

func RunBuild(cmd *cobra.Command, args []string) error {
	if err := config.SetupViper("."); err != nil {
		return err
	}

	model := config.GetModel()
	if model == "" {
		return fmt.Errorf("no hay modelo configurado en config.json")
	}

	name := config.GetProjectName()
	if name == "" {
		name = "personaje-sin-nombre"
	}

	char, err := dsl.LoadAllFromSrc("src")
	if err != nil {
		return err
	}

	systemPrompt, err := dsl.BuildSystemPrompt(char)
	if err != nil {
		return err
	}

	systemPrompt = strings.ReplaceAll(systemPrompt, `"`, `\"`) // escapado básico

	modelfile := fmt.Sprintf(`FROM %s

SYSTEM """
%s
"""

PARAMETER temperature 0.85
PARAMETER top_p 0.9
`, model, systemPrompt)

	outputFile := name + ".Modelfile"
	if err := os.WriteFile(outputFile, []byte(modelfile), 0644); err != nil {
		return err
	}

	fmt.Printf("Modelfile generado → %s\n", outputFile)
	fmt.Printf("Para crear el modelo:\n  ollama create %s -f %s\n", name, outputFile)

	return nil
}