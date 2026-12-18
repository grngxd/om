package providers

import (
	"om/internal/containers"
)

type Apt struct{}

func (a Apt) Name() string {
	return "apt-get"
}

func (a Apt) Install(container containers.Container, packages ...string) error {
	if err := container.Run("sudo", "apt-get", "update", "-qq"); err != nil {
		return err
	}

	args := append([]string{"sudo", "apt-get", "install", "-y"}, packages...)

	return container.Run(args...)
}

func (a Apt) Uninstall(container containers.Container, packages ...string) error {
	args := append([]string{"sudo", "apt-get", "remove", "-y"}, packages...)

	return container.Run(args...)
}

func (a Apt) Search(container containers.Container, query string) (string, error) {
	return container.Output("apt-cache", "search", query)
}

func (a Apt) Sync(container containers.Container) error {
	return container.Run("sudo", "apt-get", "update")
}
