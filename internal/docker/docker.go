package docker

import (
	"errors"
	"os"
	"os/exec"
)

const Image = "asciidoctor/docker-asciidoctor:latest"

var ErrNotInstalled = errors.New("docker is not installed")

func Run(workDir string, args ...string) error {
	if _, err := exec.LookPath("docker"); err != nil {
		return ErrNotInstalled
	}

	base := []string{"run", "--rm", "-v", workDir + ":/documents", "-w", "/documents", Image}
	cmd := exec.Command("docker",append(base,args...)...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}