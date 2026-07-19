package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"os"
)

var rootCmd = &cobra.Command{
	Use:   "forge",
	Short: "Forge is a minimalist CLI tool to bootstrap development environments",
	Long:  "A fast and modular CLI designed to generate project templates and open them directly in Neovim.",
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

}

func init() {
	// função para inicializar flags globais
}
