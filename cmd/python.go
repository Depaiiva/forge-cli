package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var pythonCmd = &cobra.Command{
	Use:   "python [project-name]",
	Short: "Create a basic Python project.",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		projectName := "python-app"

		if len(args) > 0 {
			projectName = args[0]
		}

		executePythonSetup(projectName)
	},
}

func executePythonSetup(projectName string) {
	fmt.Printf("Forging python environment for %s...\n", projectName)

	err := os.Mkdir(projectName, 0755)
	if err != nil {
		fmt.Println("Setup failed! details below:")
		fmt.Println(err)
		os.Exit(1)
	}

	mainCode := `def main():
  print("hello, World")

if __name__ == "__main__":
  main()`

	mainFilePath := filepath.Join(projectName, "main.py")
	err = os.WriteFile(mainFilePath, []byte(mainCode), 0644)

	if err != nil {
		fmt.Println("Faile create main.py. Details below:")
		fmt.Println(err)
	}

	fmt.Printf("%s successfully forged\n", projectName)

}

func init() {
	rootCmd.AddCommand(pythonCmd)
}
