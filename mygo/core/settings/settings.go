// Copyright 2026 Han Li and contributors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package settings

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"sort"
	"strings"
)

// Preferences of the application itself (not of vfox).
//
// The JSON keys are part of the specification in
// docs/en/dev/architecture.md#settings.

// ThemePreference is the light or dark appearance; System follows the desktop.
type ThemePreference string

// The theme preferences.
const (
	ThemeSystem ThemePreference = "system"
	ThemeLight  ThemePreference = "light"
	ThemeDark   ThemePreference = "dark"
)

// MotionPreference is how much the interface moves; System follows the
// desktop, which may ask for less motion.
type MotionPreference string

// The motion preferences.
const (
	// MotionSystem moves unless the desktop asks for less motion.
	MotionSystem MotionPreference = "system"
	// MotionFull moves whatever the desktop asks.
	MotionFull MotionPreference = "full"
	// MotionReduced does not move, which takes the least memory.
	MotionReduced MotionPreference = "reduced"
)

// LanguagePreference is the user's language choice; System follows the
// desktop locale.
type LanguagePreference string

// The language preferences.
const (
	LanguageSystem            LanguagePreference = "system"
	LanguageEnglish           LanguagePreference = "english"
	LanguageSimplifiedChinese LanguagePreference = "simplifiedChinese"
)

// LanguageCode returns the language code of the translation catalogue, or
// empty for System.
func (p LanguagePreference) LanguageCode() string {
	switch p {
	case LanguageEnglish:
		return "en"
	case LanguageSimplifiedChinese:
		return "zh"
	default:
		return ""
	}
}

// DefaultSeedColor is the brand colour used when the desktop accent colour is
// not used or not available: the orange of the vfox logo.
const DefaultSeedColor = 0xFFF28C1B

// AppSettings are the preferences of the application, persisted as JSON.
type AppSettings struct {
	// Light or dark appearance.
	Theme ThemePreference
	// Whether to derive the colour scheme from the desktop accent colour.
	UseSystemColor bool
	// ARGB seed of the colour scheme when UseSystemColor is off.
	SeedColor uint32
	// How much the interface moves.
	Motion MotionPreference
	// The user interface language.
	Language LanguagePreference
	// Path of the vfox executable chosen by the user, or empty to detect it, on
	// the machine of the application (see Environments for the others).
	VfoxExecutable string
	// Additional environment variables for vfox, such as mirror settings, on the
	// machine of the application.
	ExtraEnvironment map[string]string
	// The folders of the projects of the machine of the application that the user
	// added, in the order that they were added.
	Projects []string
	// What the user set for the other environments, such as a distribution of
	// WSL or a development container, by their ID (see core/env). Environments
	// with nothing set have no entry.
	Environments map[string]EnvironmentSettings
	// The SSH hosts that the user added, in the order that they were added.
	SSHHosts []SSHHost
	// Whether the navigation rail shows labels next to the icons.
	RailExpanded bool
	// Whether the overview lists what is in use rather than drawing its map.
	OverviewList bool
	// How the overview pictures the installations on their way, a mode of the
	// picture (ui/picture), or empty for the conveyor.
	ActivityView string
	// Whether closing the window keeps the application running without it, with
	// the other devices still connected, instead of quitting. It only means
	// something while other devices may connect.
	Lightweight bool
	// Whether other devices on the network, such as a phone or the Docker
	// gateway, may connect to the application over HTTPS. Off by default.
	WebRemote bool
	// The port that other devices connect to, or 0 for DefaultWebPort. A port
	// that is not between MinWebPort and MaxWebPort is treated as 0.
	WebPort int
	// The PEM files of the certificate and of the private key that other devices
	// get over HTTPS, or empty for a certificate that the application makes for
	// itself and signs itself.
	WebCertificate, WebKey string
	// The address at which something else publishes the server for other devices — a
	// reverse proxy, a tunnel or the gateway — such as https://vfox.example.com.
	// Pairing links and the code a phone scans carry it instead of the address of
	// this computer on the network. Empty when the interface is only reachable
	// where it runs.
	WebPublicAddress string
	// What the user chose to list for the plugins whose search takes an
	// argument, such as the distribution of Java: the plugin name, then the
	// value of the choice (`tem`). A plugin that lists its default has no entry.
	Searches map[string]string
	// Mirror prefix for GitHub downloads, for example https://gh-proxy.org/.
	// Empty means direct github.com. It prefixes the download URL of
	// releases of vfox-plus itself and the profile files of plugins.
	UpdateMirror string
	// Keys of the settings file that this version does not know, kept as
	// they are so that settings written by a newer version survive.
	Unknown map[string]interface{}
}

// LocalEnvironment is the ID of the machine of the application among the
// environments that vfox runs in.
const LocalEnvironment = "local"

// EnvironmentSettings are the settings of one environment that vfox runs in.
type EnvironmentSettings struct {
	// Path of the vfox executable in the environment, or empty to detect it.
	VfoxExecutable string `json:"vfoxExecutable,omitempty"`
	// Additional environment variables for vfox in the environment.
	ExtraEnvironment map[string]string `json:"extraEnvironment,omitempty"`
	// The folders of the projects of the environment that the user added, in the
	// order that they were added.
	Projects []string `json:"projects,omitempty"`
}

// Equal reports whether two settings of an environment are equal.
func (e EnvironmentSettings) Equal(other EnvironmentSettings) bool {
	return e.SameLaunch(other) && slices.Equal(e.Projects, other.Projects)
}

// SameLaunch reports whether two settings of an environment run vfox the same
// way.
func (e EnvironmentSettings) SameLaunch(other EnvironmentSettings) bool {
	return e.VfoxExecutable == other.VfoxExecutable && maps.Equal(e.ExtraEnvironment, other.ExtraEnvironment)
}

// IsEmpty reports whether nothing is set.
func (e EnvironmentSettings) IsEmpty() bool {
	return e.VfoxExecutable == "" && len(e.ExtraEnvironment) == 0 && len(e.Projects) == 0
}

// Environment returns the settings of the environment of id: those of the top
// level for LocalEnvironment. Its map and slice belong to s.
func (s AppSettings) Environment(id string) EnvironmentSettings {
	if id == LocalEnvironment {
		return EnvironmentSettings{VfoxExecutable: s.VfoxExecutable, ExtraEnvironment: s.ExtraEnvironment, Projects: s.Projects}
	}
	return s.Environments[id]
}

// SetEnvironment replaces the settings of the environment of id, and forgets
// those of another one than the machine of the application that set nothing.
func (s *AppSettings) SetEnvironment(id string, e EnvironmentSettings) {
	if id == LocalEnvironment {
		s.VfoxExecutable, s.ExtraEnvironment, s.Projects = e.VfoxExecutable, e.ExtraEnvironment, e.Projects
		if s.ExtraEnvironment == nil {
			s.ExtraEnvironment = map[string]string{}
		}
		return
	}
	if e.IsEmpty() {
		delete(s.Environments, id)
		return
	}
	if s.Environments == nil {
		s.Environments = map[string]EnvironmentSettings{}
	}
	s.Environments[id] = e
}

// The port that other devices connect to, when the user did not choose one, and
// the ports that they may choose: those above the ports of the system, which an
// application without privileges cannot listen on.
const (
	DefaultWebPort = 8369
	MinWebPort     = 1024
	MaxWebPort     = 65535
)

// ValidWebPort reports whether port is one that the server for other devices may
// listen on.
func ValidWebPort(port int) bool { return port >= MinWebPort && port <= MaxWebPort }

// ValidWebAddress reports whether address is a URL that a pairing link can name:
// http or https, with a host. Anything else is kept out of the links.
func ValidWebAddress(address string) bool {
	address = strings.TrimSpace(address)
	if address == "" {
		return false
	}
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return false
	}
	return u.Path == "" || u.Path == "/"
}

// EffectiveWebAddress is the public address to name in pairing links, or empty.
func (s AppSettings) EffectiveWebAddress() string {
	address := strings.TrimRight(strings.TrimSpace(s.WebPublicAddress), "/")
	if ValidWebAddress(address) {
		return address
	}
	return ""
}

// EffectiveWebPort is the port that other devices connect to.
func (s AppSettings) EffectiveWebPort() int {
	if ValidWebPort(s.WebPort) {
		return s.WebPort
	}
	return DefaultWebPort
}

// ColorSeed is the colour (0xAARRGGBB) that the colour scheme is generated from: the accent colour of the desktop while
// UseSystemColor is on and there is one, and SeedColor otherwise. An accent that is transparent, such as 0, is none.
func (s AppSettings) ColorSeed(accent uint32) uint32 {
	if s.UseSystemColor && accent>>24 != 0 {
		return 0xFF000000 | accent
	}
	return s.SeedColor
}

// DefaultSettings returns the settings of a fresh installation.
func DefaultSettings() AppSettings {
	return AppSettings{
		Theme:            ThemeSystem,
		UseSystemColor:   true,
		SeedColor:        DefaultSeedColor,
		Motion:           MotionSystem,
		Language:         LanguageSystem,
		ExtraEnvironment: map[string]string{},
		Environments:     map[string]EnvironmentSettings{},
		Searches:         map[string]string{},
		Unknown:          map[string]interface{}{},
	}
}

// knownKeys are the keys that this version reads. webInterface and remoteAccess are
// retired: the application shows no web interface on this computer any more. They
// are read only so that they are not kept as unknown keys, and they are never written.
var knownKeys = map[string]bool{
	"theme": true, "useSystemColor": true, "seedColor": true, "motion": true, "language": true,
	"vfoxExecutable": true, "extraEnvironment": true, "railExpanded": true, "overviewList": true, "activityView": true,
	"webInterface": true, "lightweight": true, "webRemote": true, "webPort": true,
	"webCertificate": true, "webKey": true, "webPublicAddress": true,
	"remoteAccess": true, "searches": true, "updateMirror": true, "environments": true,
	"projects": true, "sshHosts": true,
}

// Clone returns a copy that shares no map with s, so that it can be modified.
func (s AppSettings) Clone() AppSettings {
	s.ExtraEnvironment = maps.Clone(s.ExtraEnvironment)
	s.Projects = slices.Clone(s.Projects)
	if s.Environments != nil {
		environments := make(map[string]EnvironmentSettings, len(s.Environments))
		for id, e := range s.Environments {
			e.ExtraEnvironment = maps.Clone(e.ExtraEnvironment)
			e.Projects = slices.Clone(e.Projects)
			environments[id] = e
		}
		s.Environments = environments
	}
	s.SSHHosts = slices.Clone(s.SSHHosts)
	s.Searches = maps.Clone(s.Searches)
	s.Unknown = maps.Clone(s.Unknown)
	return s
}

// SettingsFromJSON restores settings from decoded JSON, ignoring malformed
// values.
func SettingsFromJSON(data interface{}) AppSettings {
	settings := DefaultSettings()
	settings.ExtraEnvironment = map[string]string{}
	settings.Environments = map[string]EnvironmentSettings{}
	settings.Searches = map[string]string{}
	settings.Unknown = map[string]interface{}{}
	object, ok := data.(map[string]interface{})
	if !ok {
		return settings
	}
	if theme, ok := object["theme"].(string); ok {
		switch ThemePreference(theme) {
		case ThemeSystem, ThemeLight, ThemeDark:
			settings.Theme = ThemePreference(theme)
		}
	}
	if use, ok := object["useSystemColor"].(bool); ok {
		settings.UseSystemColor = use
	}
	// JSON numbers decode as float64; a boolean is not a colour.
	if seed, ok := object["seedColor"].(float64); ok && seed == float64(uint32(seed)) && seed >= 0 {
		settings.SeedColor = uint32(seed)
	}
	if motion, ok := object["motion"].(string); ok {
		switch MotionPreference(motion) {
		case MotionSystem, MotionFull, MotionReduced:
			settings.Motion = MotionPreference(motion)
		}
	}
	if language, ok := object["language"].(string); ok {
		switch LanguagePreference(language) {
		case LanguageSystem, LanguageEnglish, LanguageSimplifiedChinese:
			settings.Language = LanguagePreference(language)
		}
	}
	if executable, ok := object["vfoxExecutable"].(string); ok && executable != "" {
		settings.VfoxExecutable = executable
	}
	if environment, ok := object["extraEnvironment"].(map[string]interface{}); ok {
		readStrings(environment, settings.ExtraEnvironment)
	}
	settings.Projects = readProjects(object["projects"])
	if environments, ok := object["environments"].(map[string]interface{}); ok {
		for id, value := range environments {
			one, ok := value.(map[string]interface{})
			if !ok || id == "" || id == LocalEnvironment {
				continue
			}
			e := EnvironmentSettings{ExtraEnvironment: map[string]string{}}
			if executable, ok := one["vfoxExecutable"].(string); ok {
				e.VfoxExecutable = executable
			}
			if environment, ok := one["extraEnvironment"].(map[string]interface{}); ok {
				readStrings(environment, e.ExtraEnvironment)
			}
			e.Projects = readProjects(one["projects"])
			if !e.IsEmpty() {
				settings.Environments[id] = e
			}
		}
	}
	settings.SSHHosts = readSSHHosts(object["sshHosts"])
	if searches, ok := object["searches"].(map[string]interface{}); ok {
		for plugin, value := range searches {
			if text, ok := value.(string); ok && text != "" {
				settings.Searches[plugin] = text
			}
		}
	}
	if mirror, ok := object["updateMirror"].(string); ok {
		settings.UpdateMirror = mirror
	}
	if expanded, ok := object["railExpanded"].(bool); ok && expanded {
		settings.RailExpanded = true
	}
	if list, ok := object["overviewList"].(bool); ok {
		settings.OverviewList = list
	}
	if view, ok := object["activityView"].(string); ok {
		settings.ActivityView = view
	}
	if lightweight, ok := object["lightweight"].(bool); ok {
		settings.Lightweight = lightweight
	}
	if remote, ok := object["webRemote"].(bool); ok {
		settings.WebRemote = remote
	}
	// JSON numbers decode as float64.
	if port, ok := object["webPort"].(float64); ok && port == float64(int(port)) && ValidWebPort(int(port)) {
		settings.WebPort = int(port)
	}
	if certificate, ok := object["webCertificate"].(string); ok {
		settings.WebCertificate = certificate
	}
	if address, ok := object["webPublicAddress"].(string); ok && ValidWebAddress(address) {
		settings.WebPublicAddress = strings.TrimRight(strings.TrimSpace(address), "/")
	}
	if key, ok := object["webKey"].(string); ok {
		settings.WebKey = key
	}
	for key, value := range object {
		if !knownKeys[key] {
			settings.Unknown[key] = value
		}
	}
	return settings
}

// readProjects reads a list of the folders of projects, each once.
func readProjects(value interface{}) []string {
	list, _ := value.([]interface{})
	var projects []string
	for _, item := range list {
		if path, ok := item.(string); ok && path != "" && !slices.Contains(projects, path) {
			projects = append(projects, path)
		}
	}
	return projects
}

// readStrings copies the entries of from whose values are text into to.
func readStrings(from map[string]interface{}, to map[string]string) {
	for key, value := range from {
		if text, ok := value.(string); ok {
			to[key] = text
		}
	}
}

// settingsJSON is the serialised form, with the keys in the order of the
// specification. encoding/json sorts map keys, so the order is written by
// hand.
func settingsJSON(settings AppSettings) string {
	environment, err := json.Marshal(settings.ExtraEnvironment)
	if err != nil {
		environment = []byte("{}")
	}
	unknown, err := json.Marshal(settings.Unknown)
	if err != nil || string(unknown) == "null" {
		unknown = []byte("{}")
	}
	var out strings.Builder
	out.WriteString("{")
	fmt.Fprintf(&out, "%q:%q,", "theme", string(settings.Theme))
	fmt.Fprintf(&out, "%q:%v,", "useSystemColor", settings.UseSystemColor)
	fmt.Fprintf(&out, "%q:%d,", "seedColor", settings.SeedColor)
	fmt.Fprintf(&out, "%q:%q,", "motion", string(settings.Motion))
	fmt.Fprintf(&out, "%q:%q", "language", string(settings.Language))
	if settings.VfoxExecutable != "" {
		quoted, _ := json.Marshal(settings.VfoxExecutable)
		fmt.Fprintf(&out, ",%q:%s", "vfoxExecutable", quoted)
	}
	fmt.Fprintf(&out, ",%q:%s", "extraEnvironment", environment)
	if len(settings.Projects) > 0 {
		if projects, err := json.Marshal(settings.Projects); err == nil {
			fmt.Fprintf(&out, ",%q:%s", "projects", projects)
		}
	}
	if len(settings.Environments) > 0 {
		if environments, err := json.Marshal(settings.Environments); err == nil {
			fmt.Fprintf(&out, ",%q:%s", "environments", environments)
		}
	}
	if len(settings.SSHHosts) > 0 {
		if hosts, err := json.Marshal(settings.SSHHosts); err == nil {
			fmt.Fprintf(&out, ",%q:%s", "sshHosts", hosts)
		}
	}
	fmt.Fprintf(&out, ",%q:%v", "railExpanded", settings.RailExpanded)
	fmt.Fprintf(&out, ",%q:%v", "overviewList", settings.OverviewList)
	if settings.ActivityView != "" {
		quoted, _ := json.Marshal(settings.ActivityView)
		fmt.Fprintf(&out, ",%q:%s", "activityView", quoted)
	}
	fmt.Fprintf(&out, ",%q:%v", "lightweight", settings.Lightweight)
	fmt.Fprintf(&out, ",%q:%v", "webRemote", settings.WebRemote)
	if ValidWebPort(settings.WebPort) {
		fmt.Fprintf(&out, ",%q:%d", "webPort", settings.WebPort)
	}
	if address := settings.EffectiveWebAddress(); address != "" {
		quoted, _ := json.Marshal(address)
		fmt.Fprintf(&out, ",%q:%s", "webPublicAddress", quoted)
	}
	for _, field := range []struct{ key, value string }{{"webCertificate", settings.WebCertificate}, {"webKey", settings.WebKey}} {
		if field.value != "" {
			quoted, _ := json.Marshal(field.value)
			fmt.Fprintf(&out, ",%q:%s", field.key, quoted)
		}
	}
	searches, err := json.Marshal(settings.Searches)
	if err != nil || string(searches) == "null" {
		searches = []byte("{}")
	}
	fmt.Fprintf(&out, ",%q:%s", "searches", searches)
	if settings.UpdateMirror != "" {
		quoted, _ := json.Marshal(settings.UpdateMirror)
		fmt.Fprintf(&out, ",%q:%s", "updateMirror", quoted)
	}
	for _, key := range sortedKeys(settings.Unknown) {
		quoted, err := json.Marshal(settings.Unknown[key])
		if err != nil {
			continue
		}
		name, _ := json.Marshal(key)
		fmt.Fprintf(&out, ",%s:%s", name, quoted)
	}
	_ = unknown
	out.WriteString("}")
	return out.String()
}

func sortedKeys(values map[string]interface{}) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// MarshalJSON serialises the settings, with the keys in the order of the
// specification.
func (s AppSettings) MarshalJSON() ([]byte, error) {
	return []byte(settingsJSON(s)), nil
}

// Equal reports whether two settings are equal, comparing environments by
// value. The unknown keys compare by their JSON encoding.
func (s AppSettings) Equal(other AppSettings) bool {
	if s.Theme != other.Theme || s.UseSystemColor != other.UseSystemColor ||
		s.SeedColor != other.SeedColor || s.Motion != other.Motion || s.Language != other.Language ||
		s.VfoxExecutable != other.VfoxExecutable || s.RailExpanded != other.RailExpanded || s.OverviewList != other.OverviewList ||
		s.ActivityView != other.ActivityView || s.Lightweight != other.Lightweight ||
		s.WebRemote != other.WebRemote || s.EffectiveWebPort() != other.EffectiveWebPort() ||
		s.WebCertificate != other.WebCertificate || s.WebKey != other.WebKey ||
		s.EffectiveWebAddress() != other.EffectiveWebAddress() ||
		s.UpdateMirror != other.UpdateMirror ||
		len(s.ExtraEnvironment) != len(other.ExtraEnvironment) || len(s.Searches) != len(other.Searches) {
		return false
	}
	for key, value := range s.ExtraEnvironment {
		if other.ExtraEnvironment[key] != value {
			return false
		}
	}
	if !slices.Equal(s.Projects, other.Projects) || !maps.EqualFunc(s.Environments, other.Environments, EnvironmentSettings.Equal) ||
		!slices.Equal(s.SSHHosts, other.SSHHosts) {
		return false
	}
	for key, value := range s.Searches {
		if other.Searches[key] != value {
			return false
		}
	}
	a, errA := json.Marshal(s.Unknown)
	b, errB := json.Marshal(other.Unknown)
	return errA == nil && errB == nil && string(a) == string(b)
}

// ParsedEnvironment is the result of ParseEnvironmentLines.
type ParsedEnvironment struct {
	// The variables of the valid lines.
	Variables map[string]string
	// The 1-based numbers of the lines that could not be parsed.
	InvalidLines []int
}

func isEnvironmentKey(key string) bool {
	if key == "" {
		return false
	}
	for i := 0; i < len(key); i++ {
		c := key[i]
		ok := c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || i > 0 && c >= '0' && c <= '9'
		if !ok {
			return false
		}
	}
	return true
}

// ParseEnvironmentLines parses `KEY=VALUE` lines into environment variables.
//
// Blank lines and lines starting with `#` are ignored. Keys must be valid
// POSIX variable names.
func ParseEnvironmentLines(text string) ParsedEnvironment {
	result := ParsedEnvironment{Variables: map[string]string{}}
	for index, rawLine := range strings.Split(text, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !found || !isEnvironmentKey(key) {
			result.InvalidLines = append(result.InvalidLines, index+1)
			continue
		}
		result.Variables[key] = strings.TrimSpace(value)
	}
	return result
}

// FormatEnvironmentLines formats environment variables as `KEY=VALUE` lines,
// sorted by key.
func FormatEnvironmentLines(variables map[string]string) string {
	keys := make([]string, 0, len(variables))
	for key := range variables {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, key+"="+variables[key])
	}
	return strings.Join(lines, "\n")
}
