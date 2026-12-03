package commands

import (
	"fmt"
	"om/internal/containers"
	"om/internal/lib/logger"
	"om/internal/providers"
	"om/internal/ui"
)

func Install(args ...string) {
	if len(args) == 0 {
		logger.Error("no package provided")
		logger.Log("usage: om install [container] <pkg>")
		return
	}

	var container containers.Container
	var pkg string

	// Explicit container: om install arch fastfetch
	if len(args) > 1 {
		var err error
		container, err = containers.Find(args[0])
		if err != nil {
			logger.Errorf("%v\n", err)
			return
		}

		pkg = args[1]
	} else {
		// Automatic selection: om install fastfetch
		var err error
		container, err = SelectContainer()
		if err != nil {
			logger.Errorf("%v\n", err)
			return
		}

		pkg = args[0]
	}

	providerName, err := providers.Detect(container)
	if err != nil {
		logger.Errorf("%v\n", err)
		return
	}

	provider, err := providers.Get(providerName)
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

	ui.PrintBanner()
	logger.Logf("installing \"%s\" using %s\n", pkg, provider.Name())
	fmt.Println()

	if err := provider.Install(container, pkg); err != nil {
		fmt.Println()
		logger.Errorf("failed to install package: %v\n", err)
		return
	}

	fmt.Println()
	logger.Successf("installed \"%s\"\n", pkg)
}
