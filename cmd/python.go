package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Depaiiva/forge-cli/pkg/runner"
)

func executePythonSetup(projectName string) {
	fmt.Printf("Forging java environment for %s...", projectName)

	err := os.Mkdir(projectName, 0755)
	if err != nil {
		fmt.Println("Setup failed! details below:")
		fmt.Println(err)
		os.Exit(1)
	}

	mainCode := `def main():
	               print(hello, World)

							if __name__ == "__main__"
							  main()`

	mainFilePath := filepath.Join(projectName, "main.py")
	err = os.WriteFile(mainFilePath, []Byte(mainCode), 0644)

	if err != nil {
		fmt.Println("Faile create main.py. Details below:")
		fmt.Println(err)
	}

	args := []string{}
}
