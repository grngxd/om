package containers

import "strings"

func parseContainers(output string) []Container {
	result := []Container{}
	lines := strings.Split(output, "\n")

	for _, line := range lines[1:] {
		columns := strings.Split(line, "|")

		if len(columns) < 4 {
			continue
		}

		name := strings.TrimSpace(columns[1])
		image := strings.TrimSpace(columns[3])

		if name == "" || image == "" {
			continue
		}

		result = append(result, New(name, image))
	}

	return result
}

func parseStatuses(output string) map[string]string {
	statuses := make(map[string]string)

	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		columns := strings.Split(line, "|")

		if len(columns) != 2 {
			continue
		}

		name := strings.TrimPrefix(strings.TrimSpace(columns[0]), "/")
		status := strings.TrimSpace(columns[1])

		if name == "" || status == "" {
			continue
		}

		statuses[name] = status
	}

	return statuses
}
