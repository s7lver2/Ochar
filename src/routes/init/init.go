package init

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"   // ← agregado explícitamente

	"ochar/src/modules/config"
)

func RunInit(cmd *cobra.Command, args []string) error {
	projectPath := "."
	if len(args) > 0 {
		projectPath = args[0]
	}

	fullPath, err := filepath.Abs(projectPath)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Join(fullPath, "src"), 0755); err != nil {
		return err
	}

	fmt.Println("Configurando nuevo proyecto...")

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("Nombre del proyecto: ")
	scanner.Scan()
	name := scanner.Text()

	fmt.Print("Autor: ")
	scanner.Scan()
	author := scanner.Text()

	fmt.Print("Versión (ej: 0.1.0): ")
	scanner.Scan()
	version := scanner.Text()

	fmt.Print("Modelo base (enter para default): ")
	scanner.Scan()
	model := scanner.Text()
	if model == "" {
		model = config.DefaultModel   // ← usa la constante de config
	}

	viper.Set("name", name)
	viper.Set("author", author)
	viper.Set("version", version)
	viper.Set("model", model)

	if err := config.SaveConfig(fullPath); err != nil {
		return fmt.Errorf("no se pudo guardar config: %w", err)
	}

	fmt.Printf("\nProyecto inicializado en: %s\n", fullPath)
	fmt.Println("→ cd", projectPath)
	fmt.Println("→ crea archivos .ochar dentro de src/")
	return nil
}