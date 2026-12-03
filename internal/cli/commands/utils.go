package commands

import (
	"fmt"
	"om/internal/containers"
	"om/internal/lib/logger"
	"om/internal/ui/colours"

	"github.com/fatih/color"
)

func SelectContainer() (containers.Container, error) {
	logger.Log("fetching containers...")

	cs, err := containers.List()
	if err != nil {
		return containers.Container{}, fmt.Errorf("failed to list containers: %w", err)
	}

	if len(cs) == 0 {
		return containers.Container{}, fmt.Errorf("no containers found")
	}

	if len(cs) == 1 {
		return cs[0], nil
	}

	statuses, err := containers.Statuses(cs)
	if err != nil {
		return containers.Container{}, fmt.Errorf("failed to get container statuses: %w", err)
	}

	fmt.Printf("\x1b[2K\r")
	logger.Log("choose a container:")

	for _, c := range cs {
		fmt.Printf("  ")

		switch statuses[c.Name] {
		case "running":
			fmt.Printf(colours.Builder("● ", color.FgGreen))
		case "exited":
			fmt.Printf(colours.Builder("○ ", color.FgRed))
		case "paused":
			fmt.Printf(colours.Builder("○ ", color.FgYellow))
		default:
			fmt.Printf(colours.Builder("○ ", color.Faint))
		}

		fmt.Printf("%s %s\n", c.Name, colours.Builder("("+c.Image+")", color.Faint))
	}

	var name string
	fmt.Printf(colours.Builder("  > ", color.Faint))

	if _, err := fmt.Scanln(&name); err != nil {
		return containers.Container{}, fmt.Errorf("failed to read container selection: %w", err)
	}

	return containers.Find(name)
}
