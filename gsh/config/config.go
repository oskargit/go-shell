package config

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
)

const Version = "1.0.3"
const Author = "Oskar Hannesson"
const BuiltOn = "2025.12.22"
const ApplicationName = "gsh"
const Description = "The mighty GO shell.\nThe one shell to rule them all or just a silly utility to find your way in the digital forest."

// const HostFolderName = "hosts"
const HostGroupDefault = "default"
const configFilePermissions = os.FileMode(0640)
const configDirPermissions = os.FileMode(0750)

var Username = "admin"
var Password = "admin"

type Config struct {
	Version    string     `json:"version"`
	RuntimeEnv RuntimeEnv `json:"runtimeEnv"`
	Location   Location   `json:"location"`
	//	Hosts      []HostItem               `json:"hosts"`
	RemoteEnv map[string]RemoteEnv `json:"remoteEnv"`
}

var configFileName string
var configFilePath string
var configHostPath string

var mainConfig Config

func validateConfig() {
	configFilePath, err := GetLocationLocal()
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(0)
	}
	//	configFilePath = filepath.Join(homeDir.String(), "."+ApplicationName)
	if _, err := os.Stat(configFilePath.String()); os.IsNotExist(err) {
		os.MkdirAll(configFilePath.String(), configDirPermissions)
	}
	configFileName = filepath.Join(configFilePath.String(), ApplicationName+"_config.json")
	if _, err := os.Stat(configFileName); os.IsNotExist(err) {
		os.Create(configFileName)
	}
	configHostPath = filepath.Join(configFilePath.String(), DIR_HOSTS, "/")
	if _, err := os.Stat(configHostPath); os.IsNotExist(err) {
		err = os.MkdirAll(configHostPath, configDirPermissions)
		if err != nil {
			log.Fatal(err)
		}
	}

	isFileEmpty, err := IsFileEmpty(configFileName)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(0)
	}
	if isFileEmpty == true {
		config := Config{}
		config.RuntimeEnv = ValidateRuntimeEnv(RuntimeEnv{})
		//config.Hosts = GetSampleHostsEntry()
		//config.RemoteEnv = GetSampleRemoteEnv()
		config.Location = ValidateLocation(Location{})
		writeConfig(config)
	}

	configHostDefaultFile := filepath.Join(configHostPath, HostGroupDefault+".json")
	if _, err := os.Stat(configHostDefaultFile); os.IsNotExist(err) {
		os.Create(configHostDefaultFile)
	}
	isFileEmpty, err = IsFileEmpty(configHostDefaultFile)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(0)
	}
	if isFileEmpty == true {
		hostGroup := createDeafaultHostGroup()
		SaveHostGroup(&hostGroup)
	}
}

func IsFileEmpty(path string) (bool, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	if fi.IsDir() {
		return false, fmt.Errorf("%s is a directory", path)
	}
	return fi.Size() == 0, nil
}

func GetMainConfig() Config {
	return mainConfig
}

func LoadConfig() {
	validateConfig()
	mainConfig = readConfig()
	modified := ValidateAndUpdateRuntimeEnv(&mainConfig)
	modified = ValidateAndUpdateLocation(&mainConfig) || modified
	modified = ValidateAndUpdateRemoteEnv(&mainConfig) || modified
	if modified {
		SaveConfig()
	}
	LoadHostGroups()
}

func SaveConfig() {
	writeConfig(mainConfig)
}

func readConfig() Config {
	// Read the file content
	byteValue, err := os.ReadFile(configFileName)
	if err != nil {
		log.Fatal("Unable to read JSON file ", configFileName, ". Error:", err)
	}
	// Parse JSON data
	var theConfig Config
	if err := json.Unmarshal(byteValue, &theConfig); err != nil {
		log.Fatal("Unable to unmarshal JSON file ", configFileName, ". Error:", err)
	}
	/*
		sort.Slice(theConfig.Hosts, func(i, j int) bool {
			return theConfig.Hosts[i].Name < theConfig.Hosts[j].Name
		})
		for i, _ := range theConfig.Hosts {
			theConfig.Hosts[i].Id = uint64(i + 1)
		}*/
	return theConfig
}

func writeConfig(config Config) {
	// Convert JSON data to byte array
	byteValue, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		log.Fatal(err)
	}

	// Write JSON data to file
	if err := os.WriteFile(configFileName, byteValue, configFilePermissions); err != nil {
		log.Fatal(err)
	}
}

func isConfigFile(dirEntry fs.DirEntry) bool {
	if dirEntry.IsDir() || !strings.HasSuffix(dirEntry.Name(), ".json") || strings.HasPrefix(dirEntry.Name(), ".") || dirEntry.Name() == ".." || strings.TrimSpace(dirEntry.Name()) == "" {
		return false
	}
	return true
}
