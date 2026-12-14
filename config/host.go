package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type HostGroup struct {
	Name        string      `json:"-"`
	Description string      `json:"description"`
	Command     string      `json:"command"`
	User        string      `json:"user"` // Blank means use host user
	PreCommand  string      `json:"preCommand"`
	Hosts       []*HostItem `json:"hosts"`
	Scripts     []Script    `json:"scripts"`
	UseSshPass  bool        `json:"useSshPass,omitempty"`
}

type HostItem struct {
	//	Id          uint64     `json:"-"` //   `json:"Id"`
	Id          int        `json:"-"` //   `json:"Id"`
	Name        string     `json:"name"`
	Group       *HostGroup `json:"-"` //`json:"group"`     // Trancient,
	Description string     `json:"description"`
	User        string     `json:"user,omitempty"` // Optional, to overwrite group command
	//	Sudoer      string `json:"sudoer"`      // Hide for now, nothing implemented yet
	Command    string `json:"command,omitempty"`    // Optional, to overwrite group command
	PreCommand string `json:"preCommand,omitempty"` // Optional, to overwrite group precommand
	UseSshPass bool   `json:"useSshPass,omitempty"`
}

type Script struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Path        string `json:"path"`
}

var hostGroupsCache map[string]*HostGroup
var nextHostId = 1

func FindNextId() int {
	nextHostId = nextHostId + 1
	return nextHostId
}

func DeleteHost(hostToDelete *HostItem) {
	group := hostToDelete.Group
	for i, host := range group.Hosts {
		if host.Id == hostToDelete.Id {
			group.Hosts = append(group.Hosts[:i], group.Hosts[i+1:]...)
			break
		}
	}
	SaveConfig()
}

func findHostIndex(hostToFind HostItem) int {
	for i, host := range GetHosts() {
		if host.Id == hostToFind.Id {
			return i
		}
	}
	return -1
}

func GetHost(id int) *HostItem {
	for _, host := range GetHosts() {
		if host.Id == id {
			return host
		}
	}
	return &HostItem{}
}

func (host *HostItem) GetHostAndPort() (string, string) {
	if strings.ContainsRune(host.Name, ':') {
		hostName := strings.Split(host.Name, ":")[0]
		portNumber := strings.Split(host.Name, ":")[1]
		return hostName, portNumber
	}
	return host.Name, ""
}

func (host *HostItem) GetHostName() string {
	hostName, _ := host.GetHostAndPort()
	return hostName
}

func (host *HostItem) GetHostNameAndNoPort() string {
	if strings.ContainsRune(host.Name, ':') {
		return strings.Split(host.Name, ":")[0]
	}
	return host.Name
}

func (host *HostItem) GetPort() string {
	_, port := host.GetHostAndPort()
	return port
}

func (host *HostItem) GetHostNameWithUser() string {
	if host.User != "" {
		return host.User + "@" + host.Name
	}
	return host.GetHostName()
}

func (host *HostItem) GetHostNameWithUserAndNoPort() string {
	if host.User != "" {
		return host.User + "@" + host.GetHostNameAndNoPort()
	}
	return host.GetHostName()
}

func (host *HostItem) GetSshCommand() []string {
	var sshCommand []string
	if host.PreCommand != "" {
		sshCommand = append(sshCommand, GetRuntimePath(host.PreCommand), "ssh")
	} else if host.Group.PreCommand != "" {
		sshCommand = append(sshCommand, GetRuntimePath(host.Group.PreCommand), "ssh")
	} else {
		sshCommand = append(sshCommand, GetRuntimePath("ssh"))
	}
	if host.GetPort() != "" {
		sshCommand = append(sshCommand, "-p", host.GetPort())
	}
	sshCommand = append(sshCommand, host.GetHostNameWithUserAndNoPort())
	return sshCommand
}

func (host *HostItem) GetScpCommand() []string {
	var scpCommand []string
	if host.PreCommand != "" {
		scpCommand = append(scpCommand, GetRuntimePath(host.PreCommand))
	} else if host.Group.PreCommand != "" {
		scpCommand = append(scpCommand, GetRuntimePath(host.Group.PreCommand), "scp")
	} else {
		scpCommand = append(scpCommand, GetRuntimePath("scp"))
	}
	if host.GetPort() != "" {
		scpCommand = append(scpCommand, "-P", host.GetPort())
	}

	return scpCommand
}

func createDeafaultHostGroup() HostGroup {
	hostGroup := HostGroup{}
	hostGroup.Name = "default"
	hostGroup.Description = "My group"
	hostGroup.Hosts = []*HostItem{}
	host := HostItem{Id: FindNextId(), Name: "localhost" /*Group: "My group",*/, Description: "My first remote node", User: "johndoe"}
	hostGroup.Hosts = append(hostGroup.Hosts, &host)
	return hostGroup
}

func LoadHostGroups() {
	hostGroupsCache = make(map[string]*HostGroup)
	entries, err := os.ReadDir(configHostPath)
	if err != nil {
		log.Fatal(err)
		os.Exit(0)
	}
	for _, e := range entries {
		if !isConfigFile(e) {
			continue
		}
		path := filepath.Join(configHostPath, e.Name())
		hostGroup := readHostGroup(path)
		hostGroup.Name = strings.TrimSuffix(e.Name(), ".json")
		hostGroupsCache[hostGroup.Name] = hostGroup
	}
}

func readHostGroup(filePath string) *HostGroup {
	// Read the file content
	byteValue, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}
	var hostGroup = unmarshalHostGroup(GetHostGroupNamesFromPath(filePath), byteValue)
	return hostGroup
}

func GetHostGroupNamesFromPath(path string) string {
	name := strings.TrimSuffix(filepath.Base(path), ".json")
	return name
}

func unmarshalHostGroup(fileName string, byteValue []byte) *HostGroup {
	var hostGroup HostGroup
	if err := json.Unmarshal(byteValue, &hostGroup); err != nil {
		log.Fatal("Error when parsing JSON file for group ", fileName, "\nRoot cause is: ", err)
	}
	hostGroup.Name = fileName
	sort.Slice(hostGroup.Hosts, func(i, j int) bool {
		return hostGroup.Hosts[i].Name < hostGroup.Hosts[j].Name
	})
	for i, _ := range hostGroup.Hosts {
		hostGroup.Hosts[i].Id = FindNextId() //common.HashTwoStrings(hostGroup.Name, hostGroup.Hosts[i].Name)
		hostGroup.Hosts[i].Group = &hostGroup
	}
	return &hostGroup
}

func SaveHostGroup(group *HostGroup) {
	path := filepath.Join(configHostPath, group.Name+".json")
	byteValue, err := json.MarshalIndent(group, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(path, byteValue, configFilePermissions); err != nil {
		log.Fatal(err)
	}
}

func NewHostGroup() *HostGroup {
	return &HostGroup{}
}

func GetHostGroup(group string) *HostGroup {
	return hostGroupsCache[group]
}

func GetHostGroupNames() []string {
	var names []string
	for name, _ := range hostGroupsCache {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
func GetHostGroups() []*HostGroup {
	var groups []*HostGroup
	for name, _ := range hostGroupsCache {
		groups = append(groups, hostGroupsCache[name])
	}
	return groups
}

func UpdateHostGroup(hostGroupId string, host *HostItem) {
	if host.Group.Name == hostGroupId {
		return
	}
	if hostGroup, ok := hostGroupsCache[host.Group.Name]; ok {
		for i, _ := range hostGroup.Hosts {
			if hostGroup.Hosts[i].Id == host.Id {
				hostGroup.Hosts = append(hostGroup.Hosts[:i], hostGroup.Hosts[i+1:]...)
				break
			}
		}
	}

	if hostGroup, ok := hostGroupsCache[hostGroupId]; ok {
		host.Group = hostGroup
		host.Id = FindNextId() //common.HashTwoStrings(hostGroup.Name, host.Name)
		hostGroup.Hosts = append(hostGroup.Hosts, host)
	}
}

func (hostGroup *HostGroup) AddHost(hostItem *HostItem) {
	if !hostGroup.ContainsHost(hostItem) {
		hostGroup.Hosts = append(hostGroup.Hosts, hostItem)
	}
	if hostItem.Group == nil || hostItem.Group != hostGroup {
		hostItem.Group = hostGroup
	}
}

func (hostGroup *HostGroup) ContainsHost(hostItem *HostItem) bool {
	for _, host := range hostGroup.Hosts {
		if host.Id == hostItem.Id {
			return true
		}
	}
	return false
}

func (hostGroup *HostGroup) RemoveHost(hostToRemove *HostItem) {
	index := -1
	for i, host := range hostGroup.Hosts {
		if host.Id == hostToRemove.Id {
			index = i
			break
		}
	}
	if index != -1 {
		hostGroup.Hosts = append(hostGroup.Hosts[:index], hostGroup.Hosts[index+1:]...)
	}
}

func ContainsHostGroup(hostGroupName string) bool {
	_, ok := hostGroupsCache[hostGroupName]
	return ok
}

func GetScriptFromHostGroup(hostInfo *HostItem, scriptName string) Script {
	for i, _ := range hostInfo.Group.Scripts {
		if hostInfo.Group.Scripts[i].Name == scriptName {
			return hostInfo.Group.Scripts[i]
		}
	}
	return Script{}
}

func FindHostByFilter(hostProvided string) []*HostItem {
	//	if strings.Contains(hostProvided, "@") {
	//		hostProvided = strings.Split(hostProvided, "@")[1]
	//	}
	hosts := []*HostItem{}
	//fmt.Println("Debug: FindHostByFilter=", hostProvided)
	for _, host := range GetHosts() {
		hostWithUser := host.GetHostNameWithUser()
		if strings.Contains(hostWithUser, hostProvided) {
			//fmt.Println("Debug: Adding", host)
			hosts = append(hosts, host)
		}
	}
	return hosts
}

func GetHosts() []*HostItem {
	hosts := []*HostItem{}
	for _, hostGroup := range hostGroupsCache {
		for i, _ := range hostGroup.Hosts {
			hosts = append(hosts, hostGroup.Hosts[i])
		}
	}
	sort.Slice(hosts, func(i, j int) bool {
		return hosts[i].Name+hosts[i].Group.Name < hosts[j].Name+hosts[j].Group.Name
	})
	return hosts
}

func GetHostGroupByName(name string) *HostGroup {
	if hostGroup, ok := hostGroupsCache[name]; ok {
		return hostGroup
	}
	return nil
}

func (host HostItem) Clone() HostItem {
	return host
}

func (host *HostItem) IsHttpPrefix() bool {
	if strings.HasPrefix(host.Name, "http://") || strings.HasPrefix(host.Name, "https://") {
		return true
	}
	return false
}

func FindHostsByNameAndDescription(host *HostItem, description string) []*HostItem {
	matchingHosts := []*HostItem{}
	searchString := host.Name + ";" + host.Group.Name + ";" + description
	for _, h := range GetHosts() {
		actString := h.Name + ";" + h.Group.Name + ";" + h.Description
		if strings.Contains(actString, searchString) {
			matchingHosts = append(matchingHosts, h)
		}
	}
	sort.SliceStable(matchingHosts, func(i, j int) bool {
		if matchingHosts[i].Name == matchingHosts[j].Name {
			return matchingHosts[i].Description < matchingHosts[j].Description
		}
		return matchingHosts[i].Name < matchingHosts[j].Name
	})

	return matchingHosts
}

func AddHostGroup(hostGroup *HostGroup) *HostGroup {
	hostGroupsCache[hostGroup.Name] = hostGroup
	SaveHostGroup(hostGroup)
	return hostGroup
}

func AddHostGroupAsBlob(blob []byte, path string) *HostGroup {
	name := GetHostGroupNamesFromPath(path)
	hostGroup := unmarshalHostGroup(name, blob)
	return AddHostGroup(hostGroup)
}

func DeleteHostGroup(toDelete *HostGroup) {
	DeleteHostGroupByName(toDelete.Name)
}

func DeleteHostGroupByName(name string) {
	hostGroupsCache[name] = nil
	delete(hostGroupsCache, name)
	path := filepath.Join(configHostPath, name+".json")
	if err := os.Remove(path); err != nil {
		log.Fatal(err)
	}
}

func (sourceHostGroup *HostGroup) Clone() *HostGroup {
	clone := &HostGroup{}
	clone.Name = sourceHostGroup.Name
	clone.Description = sourceHostGroup.Description
	clone.Command = sourceHostGroup.Command
	clone.User = sourceHostGroup.User
	clone.PreCommand = sourceHostGroup.PreCommand
	clone.Scripts = make([]Script, len(sourceHostGroup.Scripts))
	copy(clone.Scripts, sourceHostGroup.Scripts)
	clone.Hosts = make([]*HostItem, len(sourceHostGroup.Hosts))
	for i, host := range sourceHostGroup.Hosts {
		hostClone := host.Clone()
		hostClone.Group = clone
		clone.Hosts[i] = &hostClone
	}
	return clone
}

func (hostGroup *HostGroup) HostNames() []string {
	var hostNames []string
	for _, host := range hostGroup.Hosts {
		hostNames = append(hostNames, host.Name)
	}
	sort.Strings(hostNames)
	return hostNames
}

func (hostGroup *HostGroup) HostDescriptions() []string {
	var array []string
	for _, host := range hostGroup.Hosts {
		array = append(array, host.Description)
	}
	sort.Strings(array)
	return array
}

func GroupExist(hostGroupName string) bool {
	for _, name := range GetHostGroupNames() {
		if name == hostGroupName {
			return true
		}
	}
	return false
}

func FindHostGroupByName(hostGroupNameProvided string) []*HostGroup {
	hostGroups := []*HostGroup{}
	//fmt.Println("Debug: FindHostGroupByName=", hostProvided)
	for _, hostGroup := range hostGroupsCache {
		if strings.Contains(hostGroup.Name, hostGroupNameProvided) {
			//fmt.Println("Debug: Adding", host)
			hostGroups = append(hostGroups, hostGroup)
		}
	}
	return hostGroups
}
