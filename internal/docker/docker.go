package docker

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

// Image ist fest gepinnt, damit ein Update von latest das Tool nicht kaputt macht.
// Muss zur Version im Dockerfile passen.
const Image = "asciidoctor/docker-asciidoctor:1.108.1"

// Native is set inside the adocslides image: asciidoctor-revealjs runs directly, without Docker.
func Native() bool {
	return os.Getenv("ADOCSLIDES_NATIVE") != ""
}

var (
	ErrNotInstalled = errors.New("docker is not installed, get it at https://docs.docker.com/get-docker/")
	ErrNotRunning   = errors.New("docker is installed but not running, start Docker Desktop, run 'colima start' or 'sudo systemctl start docker' and try again")
)

// Check verifies that Docker is installed and running.
func Check() error {
	if Native() {
		return nil
	}
	if _, err := exec.LookPath("docker"); err != nil {
		return ErrNotInstalled
	}
	if err := exec.Command("docker", "info").Run(); err != nil {
		return ErrNotRunning
	}
	return nil
}

func Run(workDir string, args ...string) error {
	if Native() {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = workDir
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}

	if _, err := exec.LookPath("docker"); err != nil {
		return ErrNotInstalled
	}

	base := []string{"run", "--rm", "-v", workDir + ":/documents", "-w", "/documents"}
	// Unter Linux schreibt der Container sonst als root, danach darf der Nutzer dist/ nicht mehr beschreiben.
	// Getuid ist -1 auf Windows.
	if uid := os.Getuid(); uid > 0 {
		base = append(base, "--user", fmt.Sprintf("%d:%d", uid, os.Getgid()))
	}
	base = append(base, Image)
	cmd := exec.Command("docker", append(base, args...)...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
