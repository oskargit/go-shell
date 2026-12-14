package config

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

const LID_LOCAL_CONFIG_HOME = "local-config-home"
const LID_REMOTE_CONFIG_HOME = "remote-config-home"
const DIR_HOSTS = "hosts"
const DIR_INSTALL = "install"

type Location struct {
	Urls map[string]string `json:"urls"`
}

var definedLocations = []string{
	//LID_LOCAL_CONFIG_HOME,
	LID_REMOTE_CONFIG_HOME,
}

func ValidateAndUpdateLocation(config *Config) bool {
	if len(config.Location.Urls) == 0 {
		config.Location = Location{Urls: make(map[string]string)}
	}
	config.Location = ValidateLocation(config.Location)
	return true
}

func ValidateLocation(location Location) Location {
	if location.Urls == nil {
		location.Urls = make(map[string]string)
	}
	for i := 0; i < len(definedLocations); i++ {
		definedLocation := definedLocations[i]
		if _, exist := location.Urls[definedLocation]; !exist {
			location.Urls[definedLocation] = ""
		}
	}
	return location
}

func UpdateLocation(location Location) {
	mainConfig.Location = location
	SaveConfig()
}

func UpdateLocation2(locationKey string, locationValue string) {
	GetMainConfig().Location.Urls[locationKey] = locationValue
	SaveConfig()
}

func GetLocation(locationId string) (*url.URL, error) {
	locationStr := GetMainConfig().Location.Urls[locationId]
	url, err := url.Parse(locationStr)
	if err == nil {
		if url.Scheme == "" {
			err = errors.New("Unsupported URL scheme. Please edit location with http://, https:// or file://.")
		}
	}
	return url, err
}

func GetLocationRemoteHosts() (*url.URL, error) {
	url, err := GetLocation(LID_REMOTE_CONFIG_HOME)
	if err == nil {
		url.Path = filepath.Join(url.Path, DIR_HOSTS) + "/"
		_, err = validateURLResponsive(url, 0)
	}
	return url, err
}

func GetLocationLocal() (*url.URL, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(0)
	}
	homeDir = filepath.Join(homeDir, "."+ApplicationName)
	return url.Parse(homeDir)
}

func GetLocationLocalHost(fileName string) (*url.URL, error) {
	var homeDir, err = GetLocationLocal()
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(0)
	}
	homeDir.Path, err = url.JoinPath(homeDir.Path, DIR_HOSTS, fileName)
	return homeDir, err
}

func GetLocationRemoteInstall() (*url.URL, error) {
	url, err := GetLocation(LID_REMOTE_CONFIG_HOME)
	if err != nil {
		url.Path = filepath.Join(url.Path, DIR_INSTALL)
	}
	return url, err
}

func validateURLResponsive(u *url.URL, timeout time.Duration) (bool, error) {
	switch u.Scheme {
	case "http", "https":
		client := &http.Client{Timeout: timeout}
		// Prefer HEAD to avoid downloading bodies; some servers reject HEAD so fall back to GET.
		req, err := http.NewRequest("HEAD", u.String(), nil)
		if err != nil {
			return false, err
		}
		resp, err := client.Do(req)
		if err != nil {
			reqGet, _ := http.NewRequest("GET", u.String(), nil)
			resp, err = client.Do(reqGet)
			if err != nil {
				return false, err
			}
		}
		defer resp.Body.Close()
		// Treat 2xx and 3xx as responsive
		if resp.StatusCode >= 200 && resp.StatusCode < 400 {
			return true, nil
		}
		return false, fmt.Errorf("unexpected status: %s", resp.Status)
	case "file", "":
		// For file scheme or empty scheme, check file existence
		path := u.Path
		if path == "" {
			path = u.String()
		}
		_, err := os.Stat(path)
		if err == nil {
			return true, nil
		}
		return false, err

	default:
		return false, fmt.Errorf("unsupported scheme: %s", u.Scheme)
	}
}
