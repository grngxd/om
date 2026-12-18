package providers

import "om/internal/containers"

type Dnf struct{}

func (d Dnf) Name() string {
	return "dnf"
}

func (d Dnf) Install(container containers.Container, packages ...string) error {
	args := append([]string{"sudo", "dnf", "install", "-y"}, packages...)

	return container.Run(args...)
}

func (d Dnf) Uninstall(container containers.Container, packages ...string) error {
	args := append([]string{"sudo", "dnf", "remove", "-y"}, packages...)

	return container.Run(args...)
}

func (d Dnf) Search(container containers.Container, query string) (string, error) {
	return container.Output("dnf", "search", query)
}

func (d Dnf) Sync(container containers.Container) error {
	return container.Run("sudo", "dnf", "makecache")
}
