package docker

import (
	"errors"
	"os"
	"os/exec"
)

const Image = "asciidoctor/docker-asciidoctor:latest"

var (
	ErrNotInstalled = errors.New("docker is not installed, get it at https://docs.docker.com/get-docker/")
	ErrNotRunning   = errors.New("docker is installed but not running, start Docker Desktop, run 'colima start' or 'sudo systemctl start docker' and try again")
)

// Check prüft, ob Docker installiert ist und läuft.
func Check() error {
	if _, err := exec.LookPath("docker"); err != nil {
		return ErrNotInstalled
	}
	if err := exec.Command("docker", "info").Run(); err != nil {
		return ErrNotRunning
	}
	return nil
}

func Run(workDir string, args ...string) error {
	if _, err := exec.LookPath("docker"); err != nil {
		return ErrNotInstalled
	}

	base := []string{"run", "--rm", "-v", workDir + ":/documents", "-w", "/documents", Image}
	cmd := exec.Command("docker", append(base, args...)...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
