package cmd

import (
	"fmt"
	"github.com/Depaiiva/forge-cli/pkg/runner"
	"os"
)

func executeJavaSetup(projectName string) {
	fmt.Printf("Forging java environment for %s...", projectName)

	args := []string{
		"archetype:generate",
		"-DgroupId=com.example",
		"-DartifactId=" + projectName,
		"-DarchetypeArtifactId=maven-archetype-quickstart",
		"-DinterativeMode=false",
		"&&",
		"nvim",
	}

	err := runner.RunSilently("mvn", args...)

	if err != nil {
		fmt.Printf("Setup Failed! Details below: ")
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Printf("%s forged", projectName)
}
