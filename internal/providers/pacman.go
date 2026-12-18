package providers

import (
	"om/internal/containers"
)

type Pacman struct{}

func (p Pacman) Name() string {
	return "pacman"
}

func (p Pacman) Install(container containers.Container, packages ...string) error {
	args := append([]string{
		"sudo", "pacman", "-S", "--noconfirm",
	}, packages...)

	return container.Run(args...)
}

func (p Pacman) Uninstall(container containers.Container, packages ...string) error {
	args := append([]string{
		"sudo", "pacman", "-R", "--noconfirm",
	}, packages...)

	return container.Run(args...)
}

func (p Pacman) Search(container containers.Container, query string) (string, error) {
	return container.Output("pacman", "-Ss", query)
}

func (p Pacman) Sync(container containers.Container) error {
	return container.Run("sudo", "pacman", "-Sy")
}
