package config

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

type AppInfo struct {
	Path         string `json:"path"`
	ErrorMessage string `json:"errorMessage"`
}

type RuntimeEnv struct {
	OsName  string             `json:"osName"`
	AppInfo map[string]AppInfo `json:"apps"`
}

var definedApps = []string{
	"ssh",
	"scp",
	"tsh",
	"curl",
	"ssh-copy-id",
	"http",
}

func ValidateAndUpdateRuntimeEnv(config *Config) bool {
	if config.RuntimeEnv.OsName == "" || config.RuntimeEnv.AppInfo == nil {
		config.RuntimeEnv = ValidateRuntimeEnv(config.RuntimeEnv)
		return true
	}
	return true
}

func ValidateRuntimeEnv(runtimeEnv RuntimeEnv) RuntimeEnv {
	runtimeEnv.OsName = runtime.GOOS

	for i := 0; i < len(definedApps); i++ {
		definedApp := definedApps[i]
		if runtimeEnv.AppInfo == nil {
			runtimeEnv.AppInfo = make(map[string]AppInfo)
		}
		if _, exist := runtimeEnv.AppInfo[definedApp]; !exist {
			runtimeEnv.AppInfo[definedApp] = AppInfo{}
		}
	}

	for key, appInfo := range runtimeEnv.AppInfo {
		if appInfo.Path == "" {
			appInfo.Path = key
		}
		if key == "http" {
			path, err := GetDefaultBrowser()
			if err != nil {
				appInfo.Path = ""
				appInfo.ErrorMessage = err.Error()
			} else {
				appInfo.Path = path
			}
		} else {
			file, err := exec.LookPath(appInfo.Path)
			if err != nil {
				appInfo.ErrorMessage = err.Error()
			} else {
				appInfo.Path = file
				appInfo.ErrorMessage = ""
			}
		}
		runtimeEnv.AppInfo[key] = appInfo
	}
	return runtimeEnv
}

func UpdateRuntimeEnv(runtimeEnv RuntimeEnv) {
	mainConfig.RuntimeEnv = runtimeEnv
	SaveConfig()
}

func GetDefaultBrowser() (string, error) {
	switch runtime.GOOS {
	case "linux":
		cmd := exec.Command("xdg-settings", "get", "default-web-browser")
		output, err := cmd.Output()
		if err != nil {
			return "", err
		}
		execName := strings.TrimSuffix(strings.TrimSpace(string(output)), ".desktop")
		path, err := exec.LookPath(execName)
		if err != nil {
			return path, err
		}
		return path, nil
	case "darwin":
		cmd := exec.Command("defaults", "read", "com.apple.LaunchServices/com.apple.launchservices.secure", "LSHandlers")
		output, err := cmd.Output()
		if err != nil {
			return "", err
		}
		// Parsing the output for macOS is more complex and may require additional processing.
		return string(output), nil
	case "windows":
		// Windows implementation would require querying the registry.
		return "", fmt.Errorf("Not implemented for Windows")
	default:
		return "", fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
}

func GetRuntimePath(appId string) string {
	if _, exist := GetMainConfig().RuntimeEnv.AppInfo[appId]; exist {
		return GetMainConfig().RuntimeEnv.AppInfo[appId].Path
	}
	return appId
}
