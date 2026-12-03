package commands

import (
	"fmt"
	"strings"

	"om/internal/containers"
	"om/internal/lib/logger"
	"om/internal/providers"
)

func Search(args ...string) {
	if len(args) == 0 {
		logger.Error("no search query provided")
		logger.Log("usage: om search [container] <query>")
		return
	}

	var container containers.Container
	var query string

	if len(args) > 1 {
		var err error
		container, err = containers.Find(args[0])
		if err != nil {
			logger.Errorf("%v\n", err)
			return
		}

		query = strings.Join(args[1:], " ")
	} else {
		var err error
		container, err = SelectContainer()
		if err != nil {
			logger.Errorf("%v\n", err)
			return
		}

		query = args[0]
	}

	provider, err := providers.Find(container)
	if err != nil {
		logger.Errorf("%v\n", err)
		return
	}

	status, err := container.Status()
	if err != nil {
		logger.Errorf("failed to get container status: %v\n", err)
		return
	}

	if !status.Running {
		if err := container.Start(); err != nil {
			logger.Errorf("failed to start container: %v\n", err)
			return
		}

		defer func() {
			if err := container.Stop(); err != nil {
				logger.Errorf("failed to stop container: %v\n", err)
			}
		}()
	}

	logger.Logf("searching for %q using %s\n", query, provider.Name())

	if err := provider.Sync(container); err != nil {
		logger.Errorf("failed to sync package repositories: %v\n", err)
		return
	}

	results, err := provider.Search(container, query)
	if err != nil {
		logger.Errorf("search failed: %v\n", err)
		return
	}

	fmt.Println(results)
}
