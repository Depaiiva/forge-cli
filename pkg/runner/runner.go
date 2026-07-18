package runner

import (
	"bytes"
	"fmt"
	"os/exec"
)

func RunSilently(name string, args ...string) error {
	cmd := exec.Command(name, args...)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	cmd.Stdout = nil

	err := cmd.Run()

	if err != nil {
		if stderr.Len() > 0 {
			return fmt.Errorf("%s", stderr.String())
		}
		return err
	}

	return nil
}
