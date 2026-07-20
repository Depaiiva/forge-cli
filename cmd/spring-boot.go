package cmd

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/Depaiiva/forge-cli/pkg/runner"
	"github.com/spf13/cobra"
)

var dependencies []string
var buildTool string

var springCmd = &cobra.Command{
	Use:   "spring-boot [project-name]",
	Short: "Forge a Spring Boot project using Spring Initializr",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		projectName := "spring-app"

		if len(args) > 0 {
			projectName = args[0]
		}

		executeSpringBootSetup(projectName, buildTool, dependencies)
	},
}

func executeSpringBootSetup(projectName string, build string, deps []string) {
	fmt.Printf("Forging Spring Boot project '%s' via metadata API...\n", projectName)

	url := fmt.Sprintf("https://start.spring.io/starter.zip?type=%s&language=java&groupId=com.example&artifactId=%s&name=%s&description=Demo+project+for+Spring+Boot&packageName=com.example.%s&javaVersion=21",
		build, projectName, projectName, projectName)

	if len(deps) > 0 {
		depsString := strings.Join(deps, ",")
		url = fmt.Sprintf("%s&dependencies=%s", url, depsString)
	}

	zipFile := projectName + ".zip"

	err := downloadFile(url, zipFile)
	if err != nil {
		showError("Failed to connect to Spring Initializr API", err)
	}

	err = runner.RunSilently("unzip", zipFile, "-d", projectName)
	if err != nil {
		_ = os.Remove(zipFile)
		showError("Failed to extract project. Ensure 'unzip' is installed", err)
	}

	_ = os.Remove(zipFile)

	fmt.Printf("%s forged successfully\n", projectName)

	nvim := exec.Command("nvim", projectName)
	nvim.Stdin = os.Stdin
	nvim.Stdout = os.Stdout
	nvim.Stderr = os.Stderr

	err = nvim.Run()
	if err != nil {
		fmt.Printf("\nFailed to open Neovim: %v\n", err)
		os.Exit(1)
	}
}

func downloadFile(url string, filepath string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

func showError(msg string, err error) {
	fmt.Printf("\nSetup failed! %s\n", msg)
	fmt.Println(err)
	os.Exit(1)
}

func init() {
	springCmd.Flags().StringVarP(&buildTool, "build", "b", "maven-project", "Build tool to use (maven-project or gradle-project)")

	springCmd.Flags().StringSliceVarP(&dependencies, "deps", "d", []string{}, "Spring dependencies to add (e.g., web, jpa, security)")

	rootCmd.AddCommand(springCmd)
}
