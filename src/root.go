package root

import (
	"github.com/spf13/cobra"

	"ochar/src/routes/build"
	initcmd "ochar/src/routes/init"
	"ochar/src/routes/run"
	"ochar/src/modules/config"
)

const (
	ConfigFileName = "config.json"
	DefaultModel   = "llama3.1:latest"
)

var (
	// Cache de valores leídos (para evitar viper.Get en cada lugar)
	cfgProjectDir string // se setea en persistent pre-run si es necesario
)

// NewRootCommand crea y configura TODOS los comandos cobra
func NewRootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "ochar",
		Short: "Herramienta para crear personajes con Ollama (.ochar)",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Carga config solo si NO es el comando init
			if cmd.Name() == "init" {
				return nil
			}
			// Carga desde el directorio actual
			return config.SetupViper(".")
		},
	}

	// Subcomandos
	rootCmd.AddCommand(
		&cobra.Command{
			Use:   "init [ruta]",
			Short: "Inicializa un nuevo proyecto",
			Args:  cobra.MaximumNArgs(1),
			RunE:  initcmd.RunInit,  // ← usa el alias
		},
		&cobra.Command{
			Use:   "run",
			Short: "Ejecuta el personaje en modo chat",
			RunE:  run.RunRun,
		},
		&cobra.Command{
			Use:   "build",
			Short: "Genera Modelfile para Ollama",
			RunE:  build.RunBuild,
		},
	)

	return rootCmd
}