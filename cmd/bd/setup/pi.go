package setup

var piIntegration = agentsIntegration{
	name:         "Pi Coding Agent",
	setupCommand: "bd setup pi",
	readHint:     "Pi reads AGENTS.md on startup. Use /reload to refresh context or restart pi if it is already running.",
}

var piEnvProvider = defaultAgentsEnv

// InstallPi installs Pi integration.
func InstallPi() {
	env := piEnvProvider()
	if err := installPi(env); err != nil {
		setupExit(1)
	}
}

func installPi(env agentsEnv) error {
	return installAgents(env, piIntegration)
}

// CheckPi checks if Pi integration is installed.
func CheckPi() {
	env := piEnvProvider()
	if err := checkPi(env); err != nil {
		setupExit(1)
	}
}

func checkPi(env agentsEnv) error {
	return checkAgents(env, piIntegration)
}

// RemovePi removes Pi integration.
func RemovePi() {
	env := piEnvProvider()
	if err := removePi(env); err != nil {
		setupExit(1)
	}
}

func removePi(env agentsEnv) error {
	return removeAgents(env, piIntegration)
}
