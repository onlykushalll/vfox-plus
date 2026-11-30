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

// The SDKs that an environment has besides those that vfox installed: what the
// plugins find of them (`vfox link --detect`), and the plugins that could be
// added for the commands that are there (see
// docs/en/dev/remote-protocol.md#sdks-of-the-system).

package state

import (
	"errors"
	"log"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	core "github.com/version-fox/vfox-plus/mygo/core"
	"github.com/version-fox/vfox-plus/mygo/core/env"
	"github.com/version-fox/vfox-plus/mygo/core/profile"
	"github.com/version-fox/vfox-plus/mygo/core/vfox"
)

// detectionLimit is how many plugins of an environment look at once: each runs
// vfox, which runs some of the programs that it finds.
const detectionLimit = 4

// listRetry is how long a list of the plugins that failed to load stays so,
// before looking for the SDKs reads it again.
const listRetry = 3 * time.Second

// DetectionState is where looking for the SDKs of one plugin stands.
type DetectionState string

// The states.
const (
	// DetectionPending: the plugin waits for its turn to look.
	DetectionPending DetectionState = "pending"
	// DetectionRunning: vfox runs the plugin, which looks.
	DetectionRunning DetectionState = "running"
	// DetectionDone: the plugin said what it finds.
	DetectionDone DetectionState = "done"
	// DetectionUnsupported: the plugin cannot look: its SDKs are linked by hand.
	DetectionUnsupported DetectionState = "unsupported"
	// DetectionFailed: looking failed (see PluginDetection.Err).
	DetectionFailed DetectionState = "failed"
)

// PluginDetection is what is known of the SDKs of the plugin that is added as
// Plugin.
type PluginDetection struct {
	Plugin string
	// State is where looking stands. While the plugin looks again, Found, Skipped
	// and Err are those of the look before.
	State DetectionState
	// Found are the SDKs that vfox does not know yet and can link, Skipped those
	// that it leaves out, with why.
	Found   []vfox.DetectedInstall
	Skipped []vfox.SkippedInstall
	// Err is why the latest look failed, such as vfox.ErrDetectBrokenOnWindows,
	// where State is DetectionFailed.
	Err error
	// Checked is when the latest look ended, zero before one did.
	Checked time.Time
}

// PluginSuggestion is a plugin that is not added although commands of its SDK are
// on the PATH of the environment.
type PluginSuggestion struct {
	// Plugin is the name that `vfox add` takes.
	Plugin string
	// Commands are the commands that are there, and where each is.
	Commands []vfox.CommandPath
}

// SystemSDKs is what is known of the SDKs of an environment at one moment, besides
// those that vfox installed.
type SystemSDKs struct {
	// Plugins are the added plugins, in the order of the installed ones, with what
	// each finds.
	Plugins []PluginDetection
	// Suggestions are the plugins that could be added, by name.
	Suggestions []PluginSuggestion
	// Scanning reports that looking runs or waits.
	Scanning bool
	// Err is why the added plugins are not known, such as when `vfox list` failed.
	Err error
}

// Found is the number of SDKs that the plugins find and vfox can link.
func (s SystemSDKs) Found() int {
	count := 0
	for _, plugin := range s.Plugins {
		count += len(plugin.Found)
	}
	return count
}

// SystemController looks for the SDKs of an environment that vfox did not
// install, and keeps what it finds until something changes it: a task of the
// environment that changes the versions or the plugins, vfox, its configuration
// or the profiles. It only runs while vfox is ready, never for one that is too
// old, and never starts an environment. Its listeners are told when what Snapshot
// answers changes, which happens as each plugin ends its look.
type SystemController struct {
	Notifier
	model *EnvModel

	mu sync.Mutex
	// epoch counts the resets: what a look of an earlier one finds is dropped.
	epoch    uint64
	plugins  map[string]*pluginScan
	commands commandScan
	// listing reports that the list of the added plugins is awaited.
	listing bool
	// running counts the looks that run or wait; idle is closed once none does.
	running int
	idle    chan struct{}
	// tickets order the looks: the result of a later one stays.
	tickets uint64
	// slots limits how many plugins look at once.
	slots chan struct{}
	stops []Unsubscribe
}

// pluginScan is what the controller keeps of one plugin.
type pluginScan struct {
	result PluginDetection
	// ticket is that of the look whose result is kept.
	ticket uint64
	// wanted counts what puts the result out of date, from 1; seen is the value of
	// wanted that the look of the result began with.
	wanted, seen uint64
	// busy reports that a look waits or runs, again that another one was asked for
	// meanwhile.
	busy, again bool
	// declared is the name that the plugin declares, which differs from the name
	// that it is added under for an alias.
	declared string
}

// commandScan is what the controller keeps of the commands of the suggestions.
type commandScan struct {
	// candidates are the commands of each plugin that the profiles name, and found
	// where each command that is on the PATH is.
	candidates map[string][]string
	found      map[string]string
	// As those of pluginScan.
	wanted, seen uint64
	busy, again  bool
}

func newSystemController(model *EnvModel) *SystemController {
	c := &SystemController{
		model: model, plugins: map[string]*pluginScan{}, commands: commandScan{wanted: 1},
		slots: make(chan struct{}, detectionLimit),
	}
	c.stops = []Unsubscribe{
		model.Installed.AddListener(c.installedChanged),
		model.Profiles.OnChange(c.profilesChanged),
	}
	return c
}

// Snapshot returns what is known now; nothing while vfox is not ready.
func (c *SystemController) Snapshot() SystemSDKs {
	if !c.ready() {
		return SystemSDKs{}
	}
	installed, loaded := c.model.Installed.Value()
	installedErr := c.model.Installed.Error()
	c.mu.Lock()
	defer c.mu.Unlock()
	snapshot := SystemSDKs{Scanning: c.scanningLocked()}
	if !loaded {
		snapshot.Err = installedErr
		return snapshot
	}
	// The names that the added plugins stand for, whatever their case.
	added := map[string]bool{}
	for _, sdk := range installed {
		added[strings.ToLower(sdk.Name)] = true
		detection := PluginDetection{Plugin: sdk.Name, State: DetectionPending}
		if scan, ok := c.plugins[sdk.Name]; ok {
			detection = scan.result
			detection.Found, detection.Skipped = slices.Clone(detection.Found), slices.Clone(detection.Skipped)
			if scan.declared != "" {
				added[strings.ToLower(scan.declared)] = true
			}
		}
		snapshot.Plugins = append(snapshot.Plugins, detection)
	}
	for _, plugin := range slices.Sorted(maps.Keys(c.commands.candidates)) {
		if added[strings.ToLower(plugin)] {
			continue
		}
		var there []vfox.CommandPath
		for _, command := range c.commands.candidates[plugin] {
			if path, ok := c.commands.found[command]; ok {
				there = append(there, vfox.CommandPath{Name: command, Path: path})
			}
		}
		if len(there) > 0 {
			snapshot.Suggestions = append(snapshot.Suggestions, PluginSuggestion{Plugin: plugin, Commands: there})
		}
	}
	return snapshot
}

// Plugin returns what is known of the added plugin called name, and false while
// nothing looked with it.
func (c *SystemController) Plugin(name string) (PluginDetection, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	scan, ok := c.plugins[name]
	if !ok {
		return PluginDetection{}, false
	}
	detection := scan.result
	detection.Found, detection.Skipped = slices.Clone(detection.Found), slices.Clone(detection.Skipped)
	return detection, true
}

// Ensure looks, in the background, for what is not known yet and for what changed
// since it was looked for: with every added plugin that may look, and for the
// commands of the plugins that are not added. It does nothing while vfox is not
// ready, and nothing when there is nothing to do, so that an interface may call it
// whenever it shows the SDKs of the system, on every frame. The result closes once
// no look runs.
func (c *SystemController) Ensure() <-chan struct{} { return c.ensure(false) }

// Rescan looks for everything again, such as when the person asks to: it reads the
// added plugins anew and runs each one that may look. What was found stays on show
// until the new looks end.
func (c *SystemController) Rescan() <-chan struct{} { return c.ensure(true) }

func (c *SystemController) ensure(anew bool) <-chan struct{} {
	if !c.ready() || c.IsDisposed() {
		return closed()
	}
	if anew {
		c.model.Installed.Load()
	}
	installed, loaded := c.model.Installed.Value()
	loading := c.model.Installed.IsLoading()
	// A list that failed to load a moment ago is not read again at once: what
	// listens would ask again and again.
	failing := !loaded && !loading && c.model.Installed.failedWithin(listRetry)
	c.mu.Lock()
	changed := false
	if anew {
		c.invalidateLocked()
		for _, scan := range c.plugins {
			scan.again = scan.busy
		}
		c.commands.again = c.commands.busy
	}
	switch {
	case loading || !loaded && !failing:
		if !c.listing {
			c.listing, changed = true, true
			c.startLocked()
			go c.list(c.epoch)
		}
	case loaded:
		changed = c.scheduleLocked(installed)
	}
	changed = c.lookCommandsLocked() || changed
	idle := c.idleLocked()
	c.mu.Unlock()
	if changed {
		c.NotifyListeners()
	}
	return idle
}

// Detect looks with the plugin called name now, as `vfox link --detect` does,
// keeps what it finds and returns it. It blocks while the plugin looks.
func (c *SystemController) Detect(name string) (vfox.Detection, error) {
	c.mu.Lock()
	epoch := c.epoch
	c.tickets++
	ticket, wanted := c.tickets, uint64(1)
	if scan, ok := c.plugins[name]; ok {
		wanted = scan.wanted
	}
	c.mu.Unlock()
	detection, err := c.model.Cli.Detection(name)
	if !c.ready() {
		return detection, err
	}
	// Only the added plugins are kept.
	_, added := c.model.InstalledSdk(name)
	c.mu.Lock()
	scan, ok := c.plugins[name]
	if !ok && added {
		scan = &pluginScan{result: PluginDetection{Plugin: name, State: DetectionPending}, wanted: 1}
	}
	if epoch != c.epoch || scan == nil {
		c.mu.Unlock()
		return detection, err
	}
	c.plugins[name] = scan
	c.keepLocked(scan, ticket, detection, err)
	scan.seen = max(scan.seen, wanted)
	c.mu.Unlock()
	c.NotifyListeners()
	return detection, err
}

// ready reports whether vfox runs and may be asked.
func (c *SystemController) ready() bool { return c.model.Vfox.Availability() == VfoxReady }

// list waits for the list of the added plugins, and looks with them.
func (c *SystemController) list(epoch uint64) {
	for done := c.model.Installed.EnsureLoadedUnlessFailed(listRetry); ; done = c.model.Installed.EnsureLoadedUnlessFailed(listRetry) {
		<-done
		// A load that another one replaced ends before its list is in.
		if !c.model.Installed.IsLoading() {
			break
		}
	}
	installed, loaded := c.model.Installed.Value()
	ready := c.ready()
	c.mu.Lock()
	if epoch == c.epoch {
		c.listing = false
		if loaded && ready {
			c.scheduleLocked(installed)
		}
	}
	c.finishLocked()
	c.mu.Unlock()
	c.NotifyListeners()
}

// scheduleLocked starts the looks that the added plugins installed need, and
// forgets the plugins that are not added any more; it reports whether anything
// changed.
func (c *SystemController) scheduleLocked(installed []core.InstalledSdk) bool {
	changed := false
	names := make(map[string]bool, len(installed))
	for _, sdk := range installed {
		names[sdk.Name] = true
	}
	for name := range c.plugins {
		if !names[name] {
			delete(c.plugins, name)
			changed = true
		}
	}
	for _, sdk := range installed {
		scan, ok := c.plugins[sdk.Name]
		if !ok {
			scan = &pluginScan{result: PluginDetection{Plugin: sdk.Name, State: DetectionPending}, wanted: 1}
			c.plugins[sdk.Name] = scan
		}
		if !scan.busy && scan.seen < scan.wanted {
			c.lookLocked(sdk.Name, scan)
			changed = true
		}
	}
	return changed
}

// lookLocked queues the look of a plugin.
func (c *SystemController) lookLocked(name string, scan *pluginScan) {
	scan.busy, scan.result.State = true, DetectionPending
	c.startLocked()
	go c.look(c.epoch, name, scan)
}

// look runs the look of a plugin, once one of the slots is free.
func (c *SystemController) look(epoch uint64, name string, scan *pluginScan) {
	c.slots <- struct{}{}
	defer func() { <-c.slots }()
	ready := c.ready()
	c.mu.Lock()
	current := epoch == c.epoch && c.plugins[name] == scan
	// A look that Detect made meanwhile answered the question.
	satisfied := scan.seen >= scan.wanted && !scan.again
	if !current || !ready || satisfied || c.IsDisposed() {
		if current {
			scan.busy, scan.again = false, false
		}
		c.finishLocked()
		c.mu.Unlock()
		c.NotifyListeners()
		return
	}
	c.tickets++
	ticket, wanted := c.tickets, scan.wanted
	scan.again, scan.result.State = false, DetectionRunning
	c.mu.Unlock()
	c.NotifyListeners()

	traits := c.model.pluginTraits(name)
	var detection vfox.Detection
	var err error
	if traits.Detect == profile.CapabilityAbsent {
		err = vfox.ErrDetectUnsupported
	} else {
		detection, err = c.model.Cli.Detection(name)
	}

	c.mu.Lock()
	if epoch == c.epoch && c.plugins[name] == scan {
		scan.declared = traits.Name
		c.keepLocked(scan, ticket, detection, err)
		scan.seen = max(scan.seen, wanted)
		scan.busy = false
		if scan.again && scan.seen < scan.wanted {
			scan.again = false
			c.lookLocked(name, scan)
		}
	}
	c.finishLocked()
	c.mu.Unlock()
	c.NotifyListeners()
}

// keepLocked keeps what a look found, unless a later look ended before it.
func (c *SystemController) keepLocked(scan *pluginScan, ticket uint64, detection vfox.Detection, err error) {
	if ticket < scan.ticket {
		return
	}
	scan.ticket = ticket
	result := PluginDetection{Plugin: scan.result.Plugin, State: DetectionDone, Checked: time.Now()}
	switch {
	case errors.Is(err, vfox.ErrDetectUnsupported):
		result.State = DetectionUnsupported
	case err != nil:
		result.State, result.Err = DetectionFailed, err
	default:
		result.Found, result.Skipped = detection.Found, detection.Skipped
	}
	scan.result = result
}

// lookCommandsLocked starts the search for the commands of the suggestions when
// it is needed, and reports whether it did.
func (c *SystemController) lookCommandsLocked() bool {
	scan := &c.commands
	if scan.busy || scan.seen >= scan.wanted {
		return false
	}
	scan.busy = true
	c.startLocked()
	go c.lookCommands(c.epoch, scan.wanted)
	return true
}

// lookCommands looks for the commands that the profiles name.
func (c *SystemController) lookCommands(epoch, wanted uint64) {
	candidates := c.model.Profiles.Commands()
	var names []string
	for _, commands := range candidates {
		names = append(names, commands...)
	}
	slices.Sort(names)
	names = slices.Compact(names)
	ready := c.ready()
	var found []vfox.CommandPath
	var err error
	if ready && len(names) > 0 {
		found, err = c.model.findCommands(names)
	}
	if err != nil && !errors.Is(err, env.ErrNotRunning) {
		log.Printf("looking for the commands of %s: %v", c.model.ID(), err)
	}
	c.mu.Lock()
	if epoch == c.epoch {
		scan := &c.commands
		scan.busy = false
		if ready {
			scan.seen = wanted
			scan.candidates, scan.found = candidates, map[string]string{}
			for _, command := range found {
				scan.found[command.Name] = command.Path
			}
		}
		if scan.again && scan.seen < scan.wanted {
			scan.again = false
			c.lookCommandsLocked()
		}
	}
	c.finishLocked()
	c.mu.Unlock()
	c.NotifyListeners()
}

// taskFinished puts out of date what a task of the environment changed.
func (c *SystemController) taskFinished(command vfox.VfoxCommand) {
	switch command.Operation {
	case vfox.OperationInstall, vfox.OperationInstallUse, vfox.OperationUninstall, vfox.OperationLink,
		vfox.OperationLinkDetect, vfox.OperationUpdatePlugin, vfox.OperationAliasSet, vfox.OperationAliasUnset:
		c.invalidate(command.Sdk)
	case vfox.OperationAddPlugin, vfox.OperationRemovePlugin:
		// A plugin of that name may be another one now.
		c.forget(command.Sdk)
	case vfox.OperationUpdateAllPlugins:
		c.invalidate()
	}
}

// invalidate puts out of date what is known of the plugins, of every one without
// any, so that Ensure looks with them again.
func (c *SystemController) invalidate(plugins ...string) {
	c.mu.Lock()
	changed := false
	if len(plugins) == 0 {
		c.invalidateLocked()
		changed = true
	}
	for _, name := range plugins {
		if scan, ok := c.plugins[name]; ok {
			scan.wanted++
			changed = true
		}
	}
	c.mu.Unlock()
	if changed {
		c.NotifyListeners()
	}
}

func (c *SystemController) invalidateLocked() {
	for _, scan := range c.plugins {
		scan.wanted++
	}
	c.commands.wanted++
}

// forget drops what is known of the plugin called name.
func (c *SystemController) forget(name string) {
	c.mu.Lock()
	_, ok := c.plugins[name]
	delete(c.plugins, name)
	c.mu.Unlock()
	if ok {
		c.NotifyListeners()
	}
}

// reset forgets everything, such as when another vfox is used.
func (c *SystemController) reset() {
	c.mu.Lock()
	c.epoch++
	c.plugins, c.commands, c.listing = map[string]*pluginScan{}, commandScan{wanted: 1}, false
	c.mu.Unlock()
	c.NotifyListeners()
}

// installedChanged tells the listeners, once the controller has looked at all,
// that the list of the added plugins, which Snapshot answers from, changed.
func (c *SystemController) installedChanged() {
	c.mu.Lock()
	looked := c.listing || len(c.plugins) > 0 || c.commands.seen > 0
	c.mu.Unlock()
	if looked {
		c.NotifyListeners()
	}
}

// profilesChanged puts the commands of the suggestions out of date.
func (c *SystemController) profilesChanged() {
	c.mu.Lock()
	c.commands.wanted++
	looked := c.commands.seen > 0 || c.commands.busy
	c.mu.Unlock()
	if looked {
		c.NotifyListeners()
	}
}

func (c *SystemController) scanningLocked() bool {
	if c.listing || c.commands.busy {
		return true
	}
	for _, scan := range c.plugins {
		if scan.busy {
			return true
		}
	}
	return false
}

// startLocked counts a look that runs or waits, which finishLocked ends.
func (c *SystemController) startLocked() {
	if c.running == 0 {
		c.idle = make(chan struct{})
	}
	c.running++
}

func (c *SystemController) finishLocked() {
	c.running--
	if c.running == 0 {
		close(c.idle)
	}
}

// idleLocked is closed once no look runs.
func (c *SystemController) idleLocked() <-chan struct{} {
	if c.running == 0 {
		return closed()
	}
	return c.idle
}

// closed is a channel that is closed.
func closed() <-chan struct{} {
	done := make(chan struct{})
	close(done)
	return done
}

func (c *SystemController) dispose() {
	for _, stop := range c.stops {
		stop()
	}
	c.Dispose()
}

// pluginTraits reads the name and the capability of the installed plugin called
// name from its files, empty where they cannot be read.
func (m *EnvModel) pluginTraits(name string) profile.Traits {
	files, _, err := m.Vfox.Machine()
	if err != nil {
		return profile.Traits{}
	}
	directory := profile.PluginDir(files, vfox.VfoxEnvironment(m.Cli.LaunchConfig(), false), name)
	if directory == "" {
		return profile.Traits{}
	}
	tree, err := files.Tree(directory, profile.TraitEntries...)
	if err != nil {
		return profile.Traits{}
	}
	return profile.ReadTraits(tree)
}

// findCommands looks for the commands of names on the PATH of the environment.
func (m *EnvModel) findCommands(names []string) ([]vfox.CommandPath, error) {
	if find := m.workspace.options.FindCommands; find != nil {
		return find(m.id, names)
	}
	_, goos, err := m.Vfox.Machine()
	if err != nil {
		return nil, err
	}
	environment := vfox.VfoxEnvironment(m.Cli.LaunchConfig(), false)
	if m.Local() {
		return vfox.FindCommands(goos, environment, names, nil), nil
	}
	connection := m.Vfox.Connection()
	if connection == nil {
		return nil, &env.UnreachableError{Message: "The environment is not connected."}
	}
	return env.FindCommands(m.workspace.context, connection, environment, names)
}
