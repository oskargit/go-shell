package config

type RemoteEnv struct {
	InstallScript    string `json:"installScript"`
	StartupScript    string `json:"startupScript"`
	ShutdownScript   string `json:"shutdownScript"`
	ReconfigueScript string `json:"reconfigueScript"`
}

func GetSampleRemoteEnv() map[string]RemoteEnv {
	remoteEnv := RemoteEnv{}
	remoteEnv.ShutdownScript = "/home/johndoe/scripts/shutdown.sh"
	remoteEnv.StartupScript = "/home/johndoe/scripts/startup.sh"
	remoteEnv.InstallScript = "/home/johndoe/scripts/install.sh"
	remoteEnv.ReconfigueScript = "/home/johndoe/scripts/upgrade.sh"
	remoteEnvMap := make(map[string]RemoteEnv)
	remoteEnvMap["default"] = remoteEnv
	return remoteEnvMap
}

func ValidateAndUpdateRemoteEnv(config *Config) bool {
	if config.RemoteEnv == nil {
		config.RemoteEnv = GetSampleRemoteEnv()
		return true
	}
	return false
}
