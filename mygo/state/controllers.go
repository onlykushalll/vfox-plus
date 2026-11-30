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

package state

import (
	"context"
	"errors"
	"fmt"
	"log"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/settings"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// SettingsController holds the AppSettings and persists every change.
type SettingsController struct {
	Notifier
	mu       sync.Mutex
	store    settings.SettingsStore
	settings settings.AppSettings
}

// NewSettingsController creates a controller on store.
func NewSettingsController(store settings.SettingsStore) *SettingsController {
	return &SettingsController{store: store, settings: settings.DefaultSettings()}
}

// Settings returns the current settings. Its maps belong to the controller:
// change a Clone, and hand it to Update.
func (c *SettingsController) Settings() settings.AppSettings {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.settings
}

// Load loads the persisted settings.
func (c *SettingsController) Load() {
	loaded := c.store.Load()
	c.mu.Lock()
	c.settings = loaded
	c.mu.Unlock()
	c.NotifyListeners()
}

// Update applies change to a copy of the settings and saves the result,
// unless nothing changed.
func (c *SettingsController) Update(change func(settings.AppSettings) settings.AppSettings) {
	c.mu.Lock()
	updated := change(c.settings.Clone())
	if updated.Equal(c.settings) {
		c.mu.Unlock()
		return
	}
	c.settings = updated
	c.mu.Unlock()
	c.NotifyListeners()
	if err := c.store.Save(updated); err != nil {
		log.Printf("saving the settings failed: %v", err)
	}
}

// VfoxAvailability tells whether vfox can be used:
//
//   - VfoxUnknown: not checked yet;
//   - VfoxChecking: the executable is being probed, and was not usable before: a
//     vfox that worked stays usable while it is probed again (see Checking);
//   - VfoxReady: vfox runs and reported its version;
//   - VfoxNotFound: no vfox executable was found;
//   - VfoxBroken: an executable was found but did not behave like vfox, or the
//     environment could not be reached;
//   - VfoxOutdated: vfox runs, but is older than vfox.MinimumVfoxVersion, so
//     that it is only read from;
//   - VfoxStopped: the environment that vfox runs in does not run, and only the
//     user starts it.
type VfoxAvailability string

// The availability states.
const (
	VfoxUnknown  VfoxAvailability = "unknown"
	VfoxChecking VfoxAvailability = "checking"
	VfoxReady    VfoxAvailability = "ready"
	VfoxNotFound VfoxAvailability = "notFound"
	VfoxBroken   VfoxAvailability = "broken"
	VfoxOutdated VfoxAvailability = "outdated"
	VfoxStopped  VfoxAvailability = "stopped"
)

// Usable reports whether vfox answers questions: it does when it is ready, and
// when it is outdated.
func (a VfoxAvailability) Usable() bool { return a == VfoxReady || a == VfoxOutdated }

// VfoxController locates vfox, configures the Client and checks that vfox
// works, on the machine of the application or on another one that it connects
// to first (see package env).
type VfoxController struct {
	Notifier
	cli         *vfox.Client
	locator     *vfox.VfoxLocator
	environment map[string]string
	// goos is the operating system of the machine of the application.
	goos string

	// reach connects to the machine that vfox runs on, for another one than that
	// of the application, and connected is told of each connection. The
	// connections end with the context.
	reach     func(context.Context) (*env.Connection, error)
	connected func(*env.Connection)
	context   context.Context
	// connecting serializes the connections, and probing the probes, so that what
	// the latest one found is kept.
	connecting sync.Mutex
	probing    sync.Mutex

	mu           sync.Mutex
	availability VfoxAvailability
	// checks counts the probes that run or wait, and resets the calls of Reset:
	// what was connected to or probed before the latest of them is not kept.
	checks        int
	resets        int
	executable    string
	hasExecutable bool
	custom        bool
	version       string
	hasVersion    bool
	err           error
	// checked reports whether the current configuration was probed.
	checked    bool
	connection *env.Connection
	preference settings.EnvironmentSettings
}

// NewVfoxController creates a controller that configures cli for vfox on the
// machine of the application.
func NewVfoxController(cli *vfox.Client, locator *vfox.VfoxLocator, environment map[string]string) *VfoxController {
	c := &VfoxController{cli: cli, locator: locator, environment: environment, goos: runtime.GOOS, availability: VfoxUnknown}
	cli.SetCheck(c.findVersion)
	return c
}

// newRemoteVfoxController creates a controller for vfox on another machine,
// which reach connects to, and a client for it, which connects before the first
// process that it runs.
func newRemoteVfoxController(ctx context.Context, reach func(context.Context) (*env.Connection, error), connected func(*env.Connection)) *VfoxController {
	c := &VfoxController{reach: reach, connected: connected, context: ctx, availability: VfoxUnknown}
	config := vfox.VfoxLaunchConfig{Executable: vfox.ExecutableName("linux"), NeutralDirectory: "/", OS: "linux"}
	c.cli = vfox.NewClient(connectedRunner{c}, config)
	c.cli.SetPrepare(c.prepare)
	c.cli.SetCheck(c.findVersion)
	return c
}

// findVersion checks vfox for a client that does not know its version yet, such
// as before a task of an environment that no page showed: an old vfox changes
// nothing. It waits for a probe that runs, and probes where none found one.
func (c *VfoxController) findVersion() {
	c.probing.Lock()
	c.probing.Unlock() //nolint:staticcheck // SA2001: waits for the probe that runs.
	if _, found := c.Version(); !found {
		c.recheck()
	}
}

// recheck is Check, which tells of what it finds only where it differs from what
// the check before found: a question that vfox cannot answer, such as that of the
// doctor of a vfox that is missing, would else tell the interfaces to ask again,
// which would check vfox again, without end.
func (c *VfoxController) recheck() {
	c.mu.Lock()
	if !c.checked {
		c.mu.Unlock()
		c.Check()
		return
	}
	c.checks++
	before := c.foundLocked()
	c.mu.Unlock()
	c.probeAndKeep()
	c.mu.Lock()
	after := c.foundLocked()
	c.mu.Unlock()
	if after != before {
		c.NotifyListeners()
	}
}

// foundLocked is what the last check found. The caller holds c.mu.
func (c *VfoxController) foundLocked() [3]string {
	message := ""
	if c.err != nil {
		message = c.err.Error()
	}
	return [3]string{string(c.availability), c.version, message}
}

// connectedRunner runs processes on the machine that a controller is connected
// to.
type connectedRunner struct{ controller *VfoxController }

func (r connectedRunner) runner() (core.ProcessRunner, error) {
	if connection := r.controller.Connection(); connection != nil {
		return connection.Runner, nil
	}
	return nil, &env.UnreachableError{Message: "The environment is not connected."}
}

// noticeStopped checks vfox again when a command found its environment stopped
// since the controller connected to it, so that the pages say that it is.
func (r connectedRunner) noticeStopped(err error) {
	// A check that runs finds it out itself.
	if errors.Is(err, env.ErrNotRunning) && !r.controller.Checking() {
		go r.controller.recheck()
	}
}

// Run implements core.ProcessRunner.
func (r connectedRunner) Run(executable string, args []string, options core.ProcessOptions) (core.ProcessOutput, error) {
	runner, err := r.runner()
	if err != nil {
		return core.ProcessOutput{}, err
	}
	output, err := runner.Run(executable, args, options)
	r.noticeStopped(err)
	return output, err
}

// Start implements core.ProcessRunner.
func (r connectedRunner) Start(executable string, args []string, options core.ProcessOptions, listener core.ProcessListener) (core.RunningProcess, error) {
	runner, err := r.runner()
	if err != nil {
		return nil, err
	}
	process, err := runner.Start(executable, args, options, listener)
	r.noticeStopped(err)
	return process, err
}

// Availability reports whether vfox can be used.
func (c *VfoxController) Availability() VfoxAvailability {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.availability
}

// Checking reports whether vfox is being probed.
func (c *VfoxController) Checking() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.checks > 0
}

// Executable returns the executable in use, if one was found.
func (c *VfoxController) Executable() (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.executable, c.hasExecutable
}

// IsCustomExecutable reports whether the executable was chosen by the user
// rather than detected.
func (c *VfoxController) IsCustomExecutable() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.custom
}

// Version returns the vfox version, once vfox is usable.
func (c *VfoxController) Version() (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.version, c.hasVersion
}

// Error returns why vfox is not available, or why it is only read from.
func (c *VfoxController) Error() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

// Connection returns the connection to the machine that vfox runs on, or nil
// for the machine of the application and while there is none.
func (c *VfoxController) Connection() *env.Connection {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.connection
}

// Machine returns the files of the machine that vfox runs on and its operating
// system, as runtime.GOOS names it, connecting to it first.
func (c *VfoxController) Machine() (core.Files, string, error) {
	if c.reach == nil {
		return core.LocalFiles{}, c.goos, nil
	}
	if err := c.prepare(); err != nil {
		return nil, "", err
	}
	connection := c.Connection()
	if connection == nil {
		return nil, "", &env.UnreachableError{Message: "The environment is not connected."}
	}
	return connection.Files, connection.Platform.OS, nil
}

// prepare connects to the machine, unless it is connected.
func (c *VfoxController) prepare() error {
	if c.Connection() != nil {
		return nil
	}
	return c.connect(false)
}

// connect connects to the machine, again when again is true, and points the
// client at what it found.
func (c *VfoxController) connect(again bool) error {
	c.connecting.Lock()
	defer c.connecting.Unlock()
	if !again && c.Connection() != nil {
		return nil
	}
	c.mu.Lock()
	resets := c.resets
	c.mu.Unlock()
	connection, err := c.reach(c.context)
	c.mu.Lock()
	if c.resets != resets {
		c.mu.Unlock()
		return &env.UnreachableError{Message: "The environment changed while it was connected to."}
	}
	c.connection = nil
	if err == nil {
		c.connection = connection
		c.launchLocked()
	}
	c.mu.Unlock()
	if err == nil && c.connected != nil {
		c.connected(connection)
	}
	return err
}

// launchLocked points the client at the connection and the settings. The caller
// holds c.mu.
func (c *VfoxController) launchLocked() {
	executable := c.preference.VfoxExecutable
	if executable == "" {
		executable = c.connection.Executable
	}
	c.executable, c.hasExecutable = executable, executable != ""
	if executable == "" {
		executable = vfox.ExecutableName(c.connection.Platform.OS)
	}
	c.cli.SetLaunchConfig(vfox.VfoxLaunchConfig{
		Executable: executable, BaseEnvironment: c.connection.Environment,
		ExtraEnvironment: c.preference.ExtraEnvironment, NeutralDirectory: "/", OS: c.connection.Platform.OS,
	})
}

// Apply points the CLI at the executable and environment from preference and
// checks the result. It blocks while vfox is probed.
func (c *VfoxController) Apply(preference settings.EnvironmentSettings) {
	c.Configure(preference)
	c.Check()
}

// Configure points the CLI at the executable and environment from preference,
// without probing vfox, or connecting to another machine. The next
// EnsureChecked probes again. It does not notify: the settings change itself
// already rebuilds the views that show the executable, and Check notifies for
// the probe that follows.
func (c *VfoxController) Configure(preference settings.EnvironmentSettings) {
	custom := preference.VfoxExecutable != ""
	if c.reach != nil {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.preference, c.custom, c.checked = preference, custom, false
		if c.connection != nil {
			c.launchLocked()
		} else {
			c.executable, c.hasExecutable = preference.VfoxExecutable, custom
		}
		return
	}
	executable := preference.VfoxExecutable
	if !custom {
		executable = c.locator.Locate()
	}
	config := c.cli.LaunchConfig()
	config.Executable = executable
	if config.Executable == "" {
		config.Executable = vfox.VfoxExecutableName
	}
	config.BaseEnvironment = c.environment
	config.ExtraEnvironment = preference.ExtraEnvironment
	c.cli.SetLaunchConfig(config)
	c.mu.Lock()
	c.custom = custom
	c.executable, c.hasExecutable = executable, executable != ""
	c.checked = false
	c.mu.Unlock()
}

// Reset forgets the connection to another machine and what was checked, such as
// when the environment changed.
func (c *VfoxController) Reset() {
	c.mu.Lock()
	c.resets++
	c.connection, c.checked, c.availability = nil, false, VfoxUnknown
	c.version, c.hasVersion, c.err = "", false, nil
	c.mu.Unlock()
	c.cli.SetVersion("")
	c.NotifyListeners()
}

// EnsureChecked probes vfox unless this configuration was already checked.
// It blocks while vfox is probed, like Check: user interfaces call it off
// their drawing goroutine. The application starts without probing vfox at
// all; the first page that needs it triggers the probe, and every settings
// change that affects vfox re-probes through Apply at once.
func (c *VfoxController) EnsureChecked() {
	c.mu.Lock()
	checked := c.checked
	c.mu.Unlock()
	if checked {
		return
	}
	c.Check()
}

// Check runs `vfox --version` to check that vfox works, after connecting to
// another machine again. It blocks while vfox is probed, one probe at a time.
// A vfox that worked stays usable until the probe says otherwise, so that the
// pages do not give way to a loading indicator whenever a setting changes how
// vfox runs. vfox older than the minimum supported version is only read from: it
// changes nothing until the user upgrades it.
func (c *VfoxController) Check() {
	c.mu.Lock()
	if !c.availability.Usable() {
		c.availability = VfoxChecking
	}
	c.checked = true
	c.checks++
	c.mu.Unlock()
	c.NotifyListeners()
	c.probeAndKeep()
	c.NotifyListeners()
}

// probeAndKeep probes vfox and keeps what it found, unless the controller was
// reset while it did.
func (c *VfoxController) probeAndKeep() {
	c.probing.Lock()
	defer c.probing.Unlock()
	c.mu.Lock()
	resets := c.resets
	c.mu.Unlock()
	version, err := c.probe()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.checks--
	if c.resets != resets {
		return
	}
	c.cli.SetVersion(version)
	switch {
	case err == nil && !vfox.IsSupportedVersion(version):
		c.version, c.hasVersion = version, true
		c.err = &vfox.OutdatedError{Version: version}
		c.availability = VfoxOutdated
	case err == nil:
		c.version, c.hasVersion = version, true
		c.err = nil
		c.availability = VfoxReady
	default:
		c.version, c.hasVersion = "", false
		c.err = err
		var notFound *vfox.VfoxNotFoundError
		var failed *vfox.VfoxError
		var unreachable *env.UnreachableError
		switch {
		case errors.Is(err, env.ErrNotRunning):
			c.availability = VfoxStopped
		case errors.As(err, &notFound):
			c.availability = VfoxNotFound
		case errors.As(err, &failed), errors.As(err, &unreachable):
			c.availability = VfoxBroken
		default:
			c.availability = VfoxBroken
			log.Printf("checking vfox failed: %v", err)
		}
	}
}

// probe is the version of vfox.
func (c *VfoxController) probe() (string, error) {
	if c.reach != nil {
		if err := c.connect(true); err != nil {
			return "", err
		}
		if _, found := c.Executable(); !found {
			return "", &vfox.VfoxNotFoundError{Executable: c.cli.LaunchConfig().Executable, Err: errors.New("vfox was not found in this environment")}
		}
	}
	return c.cli.Version()
}

// VfoxConfigController is the vfox configuration (`vfox config`), editable
// key by key.
type VfoxConfigController struct {
	*AsyncResource[[]core.ConfigEntry]
	cli *vfox.Client
	// onSaved, when set, is told that a key was written, before the configuration
	// is read again.
	onSaved func()

	mu     sync.Mutex
	saving map[string]bool
}

// NewVfoxConfigController creates a controller on cli.
func NewVfoxConfigController(cli *vfox.Client) *VfoxConfigController {
	return &VfoxConfigController{
		AsyncResource: NewAsyncResource(cli.ConfigEntries),
		cli:           cli,
		saving:        make(map[string]bool),
	}
}

// ValueFor returns the value of key, or false if vfox does not know the key.
func (c *VfoxConfigController) ValueFor(key string) (string, bool) {
	entries, ok := c.Value()
	if !ok {
		return "", false
	}
	for _, entry := range entries {
		if entry.Key == key {
			return entry.Value, true
		}
	}
	return "", false
}

// IsList reports whether key holds a list or a table, such as
// `diagnostics.ignore` or `path.preserve`, which vfox cannot set: an interface
// offers to reset it only, and the person edits it in the file of the
// configuration.
func (c *VfoxConfigController) IsList(key string) bool {
	entries, _ := c.Value()
	return slices.ContainsFunc(entries, func(entry core.ConfigEntry) bool { return entry.Key == key && entry.List })
}

// IsSaving reports whether key is being saved.
func (c *VfoxConfigController) IsSaving(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.saving[key]
}

// Set sets key to newValue and reloads the configuration.
//
// It returns a *vfox.VfoxError if vfox rejects the value; the configuration
// is reloaded either way. It blocks until vfox is done.
func (c *VfoxConfigController) Set(key, newValue string) error {
	return c.save(key, func() error { return c.cli.SetConfig(key, newValue) })
}

// Reset resets key to its default and reloads the configuration. It blocks
// until vfox is done.
func (c *VfoxConfigController) Reset(key string) error {
	return c.save(key, func() error { return c.cli.UnsetConfig(key) })
}

func (c *VfoxConfigController) save(key string, action func() error) error {
	c.mu.Lock()
	c.saving[key] = true
	c.mu.Unlock()
	c.NotifyListeners()
	err := action()
	c.mu.Lock()
	delete(c.saving, key)
	c.mu.Unlock()
	if err == nil && c.onSaved != nil {
		c.onSaved()
	}
	<-c.Load()
	return err
}

// VersionFilter selects which versions are listed on the "available" tab.
//
//   - VersionFilterAll: every version;
//   - VersionFilterWithNote: versions carrying a note such as `LTS`;
//   - VersionFilterInstalled: versions that are installed already.
type VersionFilter string

// The version filters.
const (
	VersionFilterAll       VersionFilter = "all"
	VersionFilterWithNote  VersionFilter = "withNote"
	VersionFilterInstalled VersionFilter = "installed"
)

// SearchMemory keeps what the user chose to list for a plugin, such as the
// distribution of Java, so that the choice outlives the details that were open.
type SearchMemory interface {
	// RememberedSearch returns the value of the choice made for the plugin,
	// empty when none was made.
	RememberedSearch(plugin string) string
	// RememberSearch keeps value for the plugin; empty forgets the choice.
	RememberSearch(plugin, value string)
}

// SdkDetailController is the state of the detail view of one installed plugin.
type SdkDetailController struct {
	Notifier
	// Name is the name that vfox knows the plugin by: the alias, for a plugin
	// that was added under one.
	Name string
	// Info is the plugin metadata, loaded on demand.
	Info *AsyncResource[core.PluginInfo]
	// Versions are the installable versions, loaded on demand because the
	// search can be slow. They are the versions of the chosen search: a change
	// of SetSearch empties them and loads the next list.
	Versions *AsyncResource[[]core.AvailableVersion]
	// Aliases are the version aliases of the plugin (`vfox alias list <name>`),
	// loaded on demand for the options tab.
	Aliases *AsyncResource[[]vfox.VersionAlias]
	// Files are what the files of the installed plugin say, loaded on demand: the
	// profile that it ships, the variables and version files that it reads and
	// whether it finds installs that are already on the machine.
	Files *AsyncResource[profile.PluginFiles]
	// Detected are the SDKs that are on the machine already, which the plugin finds
	// and vfox can link (`vfox link --detect <name>`), loaded on demand; Skipped
	// are those that it leaves out.
	Detected *AsyncResource[[]vfox.DetectedInstall]

	cli *vfox.Client
	// look runs the detection of a plugin: that of the client, or that of the
	// environment, which keeps what it finds.
	look     func(string) (vfox.Detection, error)
	profiles *profile.Registry
	memory   SearchMemory
	// machine gives the files of the machine that vfox runs on.
	machine func() (core.Files, string, error)

	// resolving serializes the lookups of the profile.
	resolving  sync.Mutex
	mu         sync.Mutex
	resolution profile.Resolution
	query      string
	filter     VersionFilter
	search     string
	// chosen is whether search was set, rather than remembered.
	chosen    bool
	selection profile.Selection
	stops     []Unsubscribe
	// listed is what was worked out for the last list of versions.
	listed listedFacets
	// skipped are those of the latest look of Detected, which looks counts.
	skipped []vfox.SkippedInstall
	looks   int
}

// listedFacets are the facets of a list of versions, which starts at first and
// has count of them, and the groups of their values.
type listedFacets struct {
	first  *core.AvailableVersion
	count  int
	facets []profile.Facet
	groups []profile.Group
}

// NewSdkDetailController creates the controller for the detail view of name.
// profiles may be nil, which is the same as a registry that knows no plugin;
// memory may be nil, and then a choice is forgotten with the controller.
//
// The profile is the one of the plugin that has the name (see
// profile.Registry.Resolve). It is looked up again when the metadata of the
// plugin says which plugin it is, such as for one that was added under an
// alias, when its files are read, which may hold a profile of their own, and
// when the profiles change. The search starts at the choice that the memory
// holds.
func NewSdkDetailController(cli *vfox.Client, name string, profiles *profile.Registry, memory SearchMemory) *SdkDetailController {
	c := &SdkDetailController{Name: name, filter: VersionFilterAll, cli: cli, profiles: profiles, memory: memory}
	c.machine = func() (core.Files, string, error) { return core.LocalFiles{}, runtime.GOOS, nil }
	c.Info = NewAsyncResource(func() (core.PluginInfo, error) { return cli.PluginInfo(name) })
	c.Versions = NewAsyncResource(func() ([]core.AvailableVersion, error) {
		return cli.SearchVersions(name, c.SearchArguments()...)
	})
	c.Aliases = NewAsyncResource(func() ([]vfox.VersionAlias, error) { return cli.Aliases(name) })
	c.look = func(plugin string) (vfox.Detection, error) { return c.cli.Detection(plugin) }
	c.Detected = NewAsyncResource(c.detect)
	c.Files = NewAsyncResource(func() (profile.PluginFiles, error) { return c.readFiles(), nil })
	c.stops = []Unsubscribe{
		c.Versions.AddListener(c.NotifyListeners), c.Info.AddListener(c.resolve), c.Files.AddListener(c.resolve),
		c.Aliases.AddListener(c.NotifyListeners), c.Detected.AddListener(c.NotifyListeners), profiles.OnChange(c.resolve),
	}
	// Looked up once the changes are listened to, so that none is missed.
	c.applyProfile()
	return c
}

// readFiles reads the files of the installed plugin, from the directory that
// the environment of vfox says. The plugin is installed under the name that
// vfox knows it by (the alias when there is one); the name that it declares is
// tried when there is no such directory.
func (c *SdkDetailController) readFiles() profile.PluginFiles {
	if c.cli == nil {
		return profile.PluginFiles{}
	}
	machine, _, err := c.machine()
	if err != nil {
		log.Printf("reading the plugin %s: %v", c.Name, err)
		return profile.PluginFiles{}
	}
	// The configuration is the one of the machine, which is connected to now.
	environment := vfox.VfoxEnvironment(c.cli.LaunchConfig(), false)
	names := []string{c.Name}
	if info, ok := c.Info.Value(); ok && info.Name != "" && info.Name != c.Name {
		names = append(names, info.Name)
	}
	for _, name := range names {
		directory := profile.PluginDir(machine, environment, name)
		if directory == "" || !machine.IsDir(directory) {
			continue
		}
		tree, err := machine.Tree(directory, profile.PluginEntries...)
		if err != nil {
			log.Printf("reading the plugin %s: %v", name, err)
			return profile.PluginFiles{}
		}
		files := profile.ReadPlugin(tree)
		for _, problem := range files.Problems {
			log.Printf("the profile of the plugin %s: %s", name, problem)
		}
		return files
	}
	return profile.PluginFiles{}
}

// resolve looks the profile up again (see applyProfile). When the search that
// the list answers changes with it, what is listed, or being listed, answers
// another search: it lists the right one when somebody asked for a list, who
// would wait for it for ever otherwise.
func (c *SdkDetailController) resolve() {
	if c.applyProfile() {
		asked := c.Versions.HasValue() || c.Versions.IsLoading() || c.Versions.Error() != nil
		c.Versions.Reset()
		if asked {
			c.Versions.EnsureLoaded()
		}
	}
	c.NotifyListeners()
}

// applyProfile keeps what the registry says about the plugin, from its name,
// the name that its metadata declares and the profile that it ships, and
// reports whether the search that is listed changes with it.
func (c *SdkDetailController) applyProfile() bool {
	// One at a time: a lookup from older metadata must not follow a newer one.
	c.resolving.Lock()
	defer c.resolving.Unlock()
	var declared string
	if info, ok := c.Info.Value(); ok {
		declared = info.Name
	}
	var own *profile.Document
	if files, ok := c.Files.Value(); ok {
		own = files.Profile
	}
	resolution := c.profiles.Resolve(c.Name, declared, own)
	c.mu.Lock()
	defer c.mu.Unlock()
	if reflect.DeepEqual(resolution, c.resolution) {
		return false
	}
	before := c.resolution.Profile.Search.Arguments(c.search)
	c.resolution = resolution
	if _, offered := resolution.Profile.Search.Choice(c.search); !c.chosen || !offered {
		c.search, c.chosen = c.rememberedSearch(), false
	}
	c.listed = listedFacets{}
	return !slices.Equal(before, resolution.Profile.Search.Arguments(c.search))
}

// Profile returns what the profiles say about the plugin, and whether any
// describes it.
func (c *SdkDetailController) Profile() (profile.Profile, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.resolution.Profile, c.resolution.Found
}

// EffectiveProfile returns what an interface shows of the plugin: its profile,
// and the filters that its versions give when the profile has none. Unless the
// application or its online directory describes the plugin, what no profile
// carries is inferred from what vfox reports and from the files of the plugin:
// the description and homepage become the guide and the documentation, and the
// legacy files and environment variables those that the plugin reads. It lets
// interfaces offer filters and mirrors for every plugin, without a code change.
func (c *SdkDetailController) EffectiveProfile() (profile.Profile, bool) {
	c.mu.Lock()
	resolution := c.resolution
	c.mu.Unlock()
	versions, _ := c.Versions.Value()
	known := resolution.Profile
	if resolution.Curated {
		known.Facets = c.facets(versions)
		return known, true
	}
	info, hasInfo := c.Info.Value()
	if !resolution.Found && !hasInfo && len(versions) == 0 {
		return profile.Profile{Plugin: c.Name}, false
	}
	inferred := profile.InferredProfile(c.Name, info, nil)
	inferred.Facets = c.facets(versions)
	if files, ok := c.Files.Value(); ok {
		inferred.LegacyFiles = slices.Clone(files.LegacyFiles)
		inferred.Variables = profile.InferredVariables(files.EnvKeys)
	}
	if !resolution.Found {
		return inferred, true
	}
	return resolution.Filled(inferred), true
}

// detect is a look of Detected, whose skipped installs it keeps.
func (c *SdkDetailController) detect() ([]vfox.DetectedInstall, error) {
	c.mu.Lock()
	c.looks++
	look := c.looks
	c.mu.Unlock()
	detection, err := c.look(c.Name)
	c.mu.Lock()
	defer c.mu.Unlock()
	// A look that another one replaced says nothing any more, as for Detected.
	if look == c.looks {
		c.skipped = detection.Skipped
	}
	return detection.Found, err
}

// Skipped are the installs that the latest look of Detected found and vfox leaves
// out, with why.
func (c *SdkDetailController) Skipped() []vfox.SkippedInstall {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.skipped)
}

// CanDetect reports whether the plugin may find installs that are already on
// the machine (`vfox link --detect`): unless its files say that it cannot.
func (c *SdkDetailController) CanDetect() bool {
	files, ok := c.Files.Value()
	return !ok || files.Detect.Offered()
}

// rememberedSearch is the choice that the memory holds for the plugin, when
// the profile offers it, in the form that the controller keeps: empty for the
// default. The caller holds the lock, or has not published the controller yet.
func (c *SdkDetailController) rememberedSearch() string {
	search := c.resolution.Profile.Search
	if c.memory == nil || search == nil {
		return ""
	}
	choice, ok := search.Choice(c.memory.RememberedSearch(c.Name))
	if !ok || choice.Value == search.Default {
		return ""
	}
	return choice.Value
}

// Search returns the value of the chosen search: the short name of a
// distribution for vfox-java. It is the default of the plugin until
// SetSearch chooses another, and empty for a plugin whose search takes no
// argument.
func (c *SdkDetailController) Search() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	search := c.resolution.Profile.Search
	if search == nil {
		return ""
	}
	if c.search == "" {
		return search.Default
	}
	return c.search
}

// SearchArguments returns what follows the plugin name in the `vfox search`
// of the chosen search: nothing for the default.
func (c *SdkDetailController) SearchArguments() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.resolution.Profile.Search.Arguments(c.search)
}

// SetSearch chooses what the next search lists, by the value of one of the
// choices of the profile. The versions of the earlier choice go away at once,
// and so do the facets chosen for them; the next list is loaded by whoever asks
// for it (Versions.EnsureLoaded), because a search can be slow and the user
// may not look at the available versions at all. It refuses a value the plugin
// does not take, and a plugin whose search takes no argument.
func (c *SdkDetailController) SetSearch(value string) error {
	_, err := c.setSearch(value)
	return err
}

// ChooseSearch is SetSearch for the choice of the user: the application keeps
// it, so that it is the search of the plugin the next time the plugin is shown,
// after a restart and by every interface of the application.
func (c *SdkDetailController) ChooseSearch(value string) error {
	stored, err := c.setSearch(value)
	if err == nil && c.memory != nil {
		c.memory.RememberSearch(c.Name, stored)
	}
	return err
}

// setSearch makes value the search, and returns it in the form that is kept:
// empty for the default of the plugin.
func (c *SdkDetailController) setSearch(value string) (string, error) {
	c.mu.Lock()
	search := c.resolution.Profile.Search
	if search == nil {
		c.mu.Unlock()
		return "", fmt.Errorf("%s takes no search argument", c.Name)
	}
	choice, ok := search.Choice(value)
	if !ok {
		c.mu.Unlock()
		return "", fmt.Errorf("%s does not list %q", c.Name, value)
	}
	stored := choice.Value
	if stored == search.Default {
		stored = ""
	}
	changed := stored != c.search
	c.search, c.chosen = stored, true
	if changed {
		// Nothing of the earlier list stays, so that it can be freed.
		c.selection = nil
		c.listed = listedFacets{}
	}
	c.mu.Unlock()
	if changed {
		c.Versions.Reset()
	}
	return stored, nil
}

// Groups returns the filters that suit the versions that are listed, with the
// values that some of them have.
func (c *SdkDetailController) Groups() []profile.Group {
	versions, _ := c.Versions.Value()
	if len(versions) == 0 {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.listedLocked(versions).groups
}

// facets are the facets of the profile, or, when it has none, those that the
// versions give.
func (c *SdkDetailController) facets(versions []core.AvailableVersion) []profile.Facet {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(versions) == 0 {
		return c.resolution.Profile.Facets
	}
	return c.listedLocked(versions).facets
}

// listedLocked works out the facets and the groups of a list, once for each: the
// interface asks for them on every frame, and they only change with the list and
// with the profile (see applyProfile). The caller holds the lock.
func (c *SdkDetailController) listedLocked(versions []core.AvailableVersion) listedFacets {
	if c.listed.first != &versions[0] || c.listed.count != len(versions) {
		facets := profile.EffectiveFacets(c.resolution.Profile, versions)
		c.listed = listedFacets{
			first: &versions[0], count: len(versions), facets: facets,
			groups: profile.Profile{Facets: facets}.Groups(versions),
		}
	}
	return c.listed
}

// Selection returns the values that the user chose in the groups.
func (c *SdkDetailController) Selection() profile.Selection {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.selection
}

// ToggleFacet chooses the value of a group, or takes the choice back.
func (c *SdkDetailController) ToggleFacet(group, value string) {
	c.mu.Lock()
	c.selection = c.selection.Toggled(group, value)
	c.mu.Unlock()
	c.NotifyListeners()
}

// ClearFacets takes back every choice of the groups.
func (c *SdkDetailController) ClearFacets() {
	c.mu.Lock()
	changed := !c.selection.Empty()
	c.selection = nil
	c.mu.Unlock()
	if changed {
		c.NotifyListeners()
	}
}

// Query returns the text the available versions are filtered by.
func (c *SdkDetailController) Query() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.query
}

// SetQuery sets the filter text.
func (c *SdkDetailController) SetQuery(value string) {
	c.mu.Lock()
	changed := value != c.query
	c.query = value
	c.mu.Unlock()
	if changed {
		c.NotifyListeners()
	}
}

// Filter returns which available versions are shown.
func (c *SdkDetailController) Filter() VersionFilter {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.filter
}

// SetFilter sets which available versions are shown.
func (c *SdkDetailController) SetFilter(value VersionFilter) {
	c.mu.Lock()
	changed := value != c.filter
	c.filter = value
	c.mu.Unlock()
	if changed {
		c.NotifyListeners()
	}
}

// VisibleVersions returns the available versions matching the query and the
// filter.
//
// installed holds the installed versions. It is passed in rather than taken
// from the search output, so that it stays current after installs without
// searching again.
func (c *SdkDetailController) VisibleVersions(installed map[string]bool) []core.AvailableVersion {
	c.mu.Lock()
	query, filter, selection := c.query, c.filter, c.selection
	c.mu.Unlock()
	versions, _ := c.Versions.Value()
	needle := strings.ToLower(strings.TrimSpace(query))
	// The same facets as the groups that were chosen from.
	var filtering profile.Profile
	if !selection.Empty() {
		filtering.Facets = c.facets(versions)
	}
	var result []core.AvailableVersion
	for _, version := range versions {
		if matchesFilter(version, filter, installed) && matchesQuery(version, needle) && filtering.Matches(selection, version) {
			result = append(result, version)
		}
	}
	return result
}

func matchesFilter(version core.AvailableVersion, filter VersionFilter, installed map[string]bool) bool {
	switch filter {
	case VersionFilterWithNote:
		return version.HasNote
	case VersionFilterInstalled:
		return installed[version.Version]
	default:
		return true
	}
}

func matchesQuery(version core.AvailableVersion, needle string) bool {
	return needle == "" || strings.Contains(strings.ToLower(version.Version), needle) ||
		version.HasNote && strings.Contains(strings.ToLower(version.Note), needle)
}

// Dispose releases every resource.
func (c *SdkDetailController) Dispose() {
	for _, stop := range c.stops {
		stop()
	}
	c.Info.Dispose()
	c.Versions.Dispose()
	c.Aliases.Dispose()
	c.Detected.Dispose()
	c.Files.Dispose()
	c.Notifier.Dispose()
}
