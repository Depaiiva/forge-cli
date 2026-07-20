package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/Depaiiva/forge-cli/pkg/runner"
	"github.com/spf13/cobra"
)

var javaCmd = &cobra.Command{
	Use:   "java [project-name]",
	Short: "scaffold a simple Java project with Maven",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		projectName := "java-app"

		if len(args) > 0 {
			projectName = args[0]
		}

		executeJavaSetup(projectName)
	},
}

func executeJavaSetup(projectName string) {
	fmt.Printf("Forging java environment for %s...", projectName)

	args := []string{
		"archetype:generate",
		"-DgroupId=com.example",
		"-DartifactId=" + projectName,
		"-DarchetypeArtifactId=maven-archetype-quickstart",
		"-DinterativeMode=false",
	}

	err := runner.RunSilently("mvn", args...)

	if err != nil {
		fmt.Printf("\nSetup Failed! Details below: ")
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Printf("\n%s forged\n", projectName)

	nvim := exec.Command("nvim", projectName)

	nvim.Stderr = os.Stderr
	nvim.Stdout = os.Stdout
	nvim.Stdin = os.Stdin

	err = nvim.Run()
	if err != nil {
		fmt.Printf("Failed to open Neovim:")
		fmt.Println(err)
		os.Exit(1)
	}

}

func init() {
	rootCmd.AddCommand(javaCmd)
}
