/*
Package support provides methods for collecting and printing support information
about system.

By default, it collects information about the application and environment:
  - App name
  - App version
  - Go version used for build
  - Binary SHA checksum
  - Git commit SHA checksum

There are also some sub-packages to collect/parse additional information:
  - apps: Extracting apps versions info
  - deps: Extracting dependency information from gomod data
  - pkgs: Collecting information about installed packages
  - services: Collecting information about services
  - fs: Collecting information about the file system
  - network: Collecting information about the network
  - resources: Collecting information about CPU and memory
  - kernel: Collecting information from OS kernel

Example of collecting maximum information about the application and system:

	support.Collect("TestApp", "12.3.4").
	  WithRevision("fc8d81e").
	  WithDeps(deps.Extract(gomodData)).
	  WithApps(apps.Golang(), apps.GCC()).
	  WithPackages(pkgs.Collect("rpm", "go,golang", "java,jre,jdk", "nano")).
	  WithServices(services.Collect("firewalld", "nginx")).
	  WithChecks(myAppAvailabilityCheck()).
	  WithEnvVars("LANG", "PAGER", "SSH_CLIENT").
	  WithNetwork(network.Collect("https://cloudflare.com/cdn-cgi/trace")).
	  WithFS(fs.Collect()).
	  WithResources(resources.Collect()).
	  WithKernel(kernel.Collect("vm.nr_hugepages*", "vm.swappiness")).
	  Print()

Also, you can encode data to JSON/GOB and send it to your server instead of printing
it to the console.

	info := support.Collect("TestApp", "12.3.4").
	  WithRevision("fc8d81e").
	  WithDeps(deps.Extract(gomodData)).
	  WithApps(apps.Golang(), apps.GCC()).
	  WithPackages(pkgs.Collect("rpm", "go,golang", "java,jre,jdk", "nano")).
	  WithServices(services.Collect("firewalld", "nginx")).
	  WithChecks(myAppAvailabilityCheck()).
	  WithEnvVars("LANG", "PAGER", "SSH_CLIENT").
	  WithNetwork(network.Collect("https://cloudflare.com/cdn-cgi/trace")).
	  WithFS(fs.Collect()).
	  WithResources(resources.Collect()).
	  WithKernel(kernel.Collect("vm.nr_hugepages*", "vm.swappiness"))

	b, _ := json.Marshal(info)

	fmt.Println(string(b))
*/
package support

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/essentialkaos/ek/v14/fmtc"
	"github.com/essentialkaos/ek/v14/fmtutil"
	"github.com/essentialkaos/ek/v14/hashutil"
	"github.com/essentialkaos/ek/v14/mathutil"
	"github.com/essentialkaos/ek/v14/strutil"
)

// ////////////////////////////////////////////////////////////////////////////////// //

// CheckStatus represents the result status of a custom check
type CheckStatus string

const (
	CHECK_OK    CheckStatus = "ok"
	CHECK_ERROR CheckStatus = "error"
	CHECK_WARN  CheckStatus = "warn"
	CHECK_SKIP  CheckStatus = "skip"
)

// ServiceStatus represents the current running state of a service
type ServiceStatus string

const (
	STATUS_WORKS   ServiceStatus = "works"
	STATUS_STOPPED ServiceStatus = "stopped"
	STATUS_UNKNOWN ServiceStatus = "unknown"
)

// ////////////////////////////////////////////////////////////////////////////////// //

// Info contains all collected support information and can be encoded to JSON or GOB
type Info struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Binary  string `json:"binary"`

	Build     *BuildInfo     `json:"build,omitempty"`
	OS        *OSInfo        `json:"os,omitempty"`
	System    *SystemInfo    `json:"system,omitempty"`
	Network   *NetworkInfo   `json:"network,omitempty"`
	Resources *ResourcesInfo `json:"resources,omitempty"`
	Kernel    KernelParams   `json:"kernel,omitempty"`
	FS        FSInfos        `json:"fs,omitempty"`
	Pkgs      Pkgs           `json:"pkgs,omitempty"`
	Services  Services       `json:"services,omitempty"`
	Deps      Deps           `json:"deps,omitempty"`
	Apps      Apps           `json:"apps,omitempty"`
	Checks    Checks         `json:"checks,omitempty"`
	Env       EnvVars        `json:"env,omitempty"`
}

// BuildInfo contains metadata about the binary and the Go toolchain used to build it
type BuildInfo struct {
	GoVersion string `json:"go_version"`
	GoArch    string `json:"go_arch"`
	GoOS      string `json:"go_os"`
	CGO       bool   `json:"cgo"`

	GitSHA string `json:"git_sha,omitempty"`
	BinSHA string `json:"bin_sha,omitempty"`
}

// OSInfo contains extended OS identification fields parsed from the system release file
type OSInfo struct {
	Name        string `json:"name,omitempty"`
	PrettyName  string `json:"pretty_name,omitempty"`
	Version     string `json:"version,omitempty"`
	Build       string `json:"build,omitempty"`
	ID          string `json:"id,omitempty"`
	IDLike      string `json:"id_like,omitempty"`
	VersionID   string `json:"version_id,omitempty"`
	VersionCode string `json:"version_code,omitempty"`
	PlatformID  string `json:"platform_id,omitempty"`
	CPE         string `json:"cpe,omitempty"`

	coloredName       string
	coloredPrettyName string
}

// SystemInfo contains basic host-level information such as hostname, arch, and kernel
// version
type SystemInfo struct {
	Name                   string  `json:"name"`
	ID                     string  `json:"id"`
	Arch                   string  `json:"arch"`
	Kernel                 string  `json:"kernel"`
	ContainerEngine        string  `json:"container_engine,omitempty"`
	ContainerCPUQuota      float64 `json:"container_cpu,omitzero"`
	ContainerCPUQuotaUnlim bool    `json:"container_cpu_unlim"`
	ContainerMemLimit      uint64  `json:"container_memory,omitzero"`
	ContainerMemLimitUnlim bool    `json:"container_memory_unlim"`
}

// NetworkInfo contains basic network configuration including hostname and IP addresses
type NetworkInfo struct {
	Hostname string   `json:"hostname"`
	PublicIP string   `json:"public_ip,omitempty"`
	IPv4     []string `json:"ipv4"`
	IPv6     []string `json:"ipv6,omitempty"`
}

// FSInfo contains usage statistics for a single mounted filesystem
type FSInfo struct {
	Path   string `json:"path,omitempty"`
	Device string `json:"device,omitempty"`
	Type   string `json:"type,omitempty"`
	Used   uint64 `json:"used,omitempty"`
	Free   uint64 `json:"free,omitempty"`
}

// FSInfos is a slice of [FSInfo] entries
type FSInfos []FSInfo

// ResourcesInfo contains information about CPU, memory, and swap usage
type ResourcesInfo struct {
	CPU       []CPUInfo `json:"cpu"`
	MemTotal  uint64    `json:"mem_total,omitempty"`
	MemFree   uint64    `json:"mem_free,omitempty"`
	MemUsed   uint64    `json:"mem_used,omitempty"`
	SwapTotal uint64    `json:"swap_total,omitempty"`
	SwapFree  uint64    `json:"swap_free,omitempty"`
	SwapUsed  uint64    `json:"swap_used,omitempty"`
}

// CPUInfo contains the model name and topology of a single CPU
type CPUInfo struct {
	Model   string `json:"model"`
	Threads int    `json:"threads"`
	Cores   int    `json:"cores"`
}

// Service contains the name, status, and enablement state of a system service
type Service struct {
	Name      string        `json:"name"`
	Status    ServiceStatus `json:"status"`
	IsPresent bool          `json:"is_present"`
	IsEnabled bool          `json:"is_enabled"`
}

// Services is a slice of Service entries
type Services []Service

// App contains the name and version of an installed application
type App struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// Apps is a slice of [App] entries
type Apps []App

// Pkg contains basic information about package
type Pkg = App

// Pkgs is a slice with packages info
type Pkgs = Apps

// Dep contains the import path, version, and optional extra metadata for a Go
// dependency
type Dep struct {
	Path    string `json:"path"`
	Version string `json:"version"`
	Extra   string `json:"extra"`
}

// Deps is a slice of [Dep] entries
type Deps []Dep

// EnvVar contains a single environment variable key-value pair
type EnvVar struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// EnvVars is a slice of [EnvVar] entries
type EnvVars []EnvVar

// KernelParam contains info about kernel parameter
type KernelParam = EnvVar

// KernelParams is a slice with kernel parameters
type KernelParams = EnvVars

// Check contains the result of a custom application-defined health or availability
// check
type Check struct {
	Status  CheckStatus `json:"status"`
	Title   string      `json:"title"`
	Message string      `json:"message,omitempty"`
}

// Checks is a slice of checks
type Checks []Check

// ////////////////////////////////////////////////////////////////////////////////// //

var buildInfoProvider = debug.ReadBuildInfo

// ////////////////////////////////////////////////////////////////////////////////// //

// Collect creates a new Info instance with the given application name and version,
// and automatically populates build, OS, and system information
func Collect(app, ver string) *Info {
	bin, _ := os.Executable()

	if bin != "" {
		bin = filepath.Base(bin)
	}

	info := &Info{
		Name:    app,
		Version: ver,
		Binary:  bin,
	}

	info.appendBuildInfo()
	info.appendOSInfo()
	info.appendSystemInfo()

	return info
}

// ////////////////////////////////////////////////////////////////////////////////// //

// WithDeps attaches the list of Go module dependencies to the support info
func (i *Info) WithDeps(deps []Dep) *Info {
	if i == nil {
		return nil
	}

	if len(deps) > 0 {
		i.Deps = deps
	}

	return i
}

// WithRevision sets the Git commit SHA
func (i *Info) WithRevision(rev string) *Info {
	if i == nil {
		return nil
	}

	if rev != "" && i.Build != nil {
		i.Build.GitSHA = rev
	}

	return i
}

// WithPackages attaches the list of installed system packages to the support info
func (i *Info) WithPackages(pkgs []Pkg) *Info {
	if i == nil {
		return nil
	}

	i.Pkgs = append(i.Pkgs, pkgs...)

	return i
}

// WithServices attaches the list of system services to the support info
func (i *Info) WithServices(services []Service) *Info {
	if i == nil {
		return nil
	}

	i.Services = append(i.Services, services...)

	return i
}

// WithApps attaches one or more external application entries to the support info
func (i *Info) WithApps(apps ...App) *Info {
	if i == nil {
		return nil
	}

	i.Apps = append(i.Apps, apps...)

	return i
}

// WithChecks attaches one or more custom check results to the support info
func (i *Info) WithChecks(check ...Check) *Info {
	if i == nil {
		return nil
	}

	i.Checks = append(i.Checks, check...)

	return i
}

// WithEnvVars reads the named environment variables from the process environment
// and attaches any non-empty ones to the support info
func (i *Info) WithEnvVars(vars ...string) *Info {
	if i == nil {
		return nil
	}

	for _, k := range vars {
		if k == "" {
			continue
		}

		v := os.Getenv(k)

		if v != "" {
			i.Env = append(i.Env, EnvVar{k, v})
		}
	}

	return i
}

// WithNetwork attaches the collected network information to the support info
func (i *Info) WithNetwork(info *NetworkInfo) *Info {
	if i == nil {
		return nil
	}

	i.Network = info

	return i
}

// WithFS attaches the collected filesystem mount information to the support info
func (i *Info) WithFS(info []FSInfo) *Info {
	if i == nil {
		return nil
	}

	i.FS = info

	return i
}

// WithResources attaches the collected CPU and memory resource information to the
// support info
func (i *Info) WithResources(info *ResourcesInfo) *Info {
	if i == nil {
		return nil
	}

	i.Resources = info

	return i
}

// WithKernel attaches the collected kernel parameter values to the support info
func (i *Info) WithKernel(info []KernelParam) *Info {
	if i == nil {
		return nil
	}

	i.Kernel = info

	return i
}

// ////////////////////////////////////////////////////////////////////////////////// //

// Print renders all collected support information to stdout in a human-readable format
func (i *Info) Print() {
	if i == nil {
		return
	}

	fmtutil.SeparatorTitleColorTag = "{s-}"
	fmtutil.SeparatorFullscreen = false
	fmtutil.SeparatorColorTag = "{s-}"
	fmtutil.SeparatorSize = 80
	fmtutil.SeparatorTitleAlign = fmtutil.LEFT

	i.printAppInfo()
	i.printOSInfo()
	i.printResourcesInfo()
	i.printKernelInfo()
	i.printNetworkInfo()
	i.printFSInfo()
	i.printEnvVars()
	i.printPackagesInfo()
	i.printServicesInfo()
	i.printAppsInfo()
	i.printChecksInfo()
	i.printDependencies()

	fmtutil.Separator(false)
}

// ////////////////////////////////////////////////////////////////////////////////// //

// appendBuildInfo appends build info
func (i *Info) appendBuildInfo() {
	i.Build = &BuildInfo{
		GoVersion: strings.TrimPrefix(runtime.Version(), "go"),
		GoArch:    runtime.GOARCH,
		GoOS:      runtime.GOOS,
	}

	binSHA := hashutil.File(i.Binary, sha256.New()).String()
	info, ok := buildInfoProvider()

	if ok {
		for _, s := range info.Settings {
			switch s.Key {
			case "CGO_ENABLED":
				if s.Value == "1" {
					i.Build.CGO = true
				}
			case "vcs.revision":
				if len(s.Value) > 7 {
					i.Build.GitSHA = s.Value[:7]
				}
			}
		}
	}

	i.Build.BinSHA = strutil.Head(binSHA, 7)
}

// printAppInfo prints info about app
func (i *Info) printAppInfo() {
	fmtutil.Separator(false, "APPLICATION")

	name := i.Name

	if !strings.EqualFold(i.Name, i.Binary) {
		name += fmtc.Sprintf(" {s-}(%s){!}", i.Binary)
	}

	format(7, true,
		"Name", name,
		"Version", i.Version,
	)

	if i.Build == nil {
		return
	}

	goInfo := fmtc.Sprintf("%s {s}(%s/%s){!}", i.Build.GoVersion, i.Build.GoOS, i.Build.GoArch)

	if i.Build.CGO {
		goInfo += fmtc.Sprint(" {s}+CGO{!}")
	}

	format(7, false,
		"Go", goInfo,
		"Git SHA", i.Build.GitSHA+getHashColorBullet(i.Build.GitSHA),
		"Bin SHA", i.Build.BinSHA+getHashColorBullet(i.Build.BinSHA),
	)
}

// printOSInfo prints info about OS and system
func (i *Info) printOSInfo() {
	if i.OS == nil && i.System == nil {
		return
	}

	fmtutil.Separator(false, "SYSTEM")

	if i.OS != nil {
		format(12, true,
			"Name", strutil.Q(i.OS.coloredName, i.OS.Name),
			"Pretty Name", strutil.Q(i.OS.coloredPrettyName, i.OS.PrettyName),
			"Version", i.OS.Version,
			"ID", i.OS.ID,
			"ID Like", i.OS.IDLike,
			"Version ID", i.OS.VersionID,
			"Version Code", i.OS.VersionCode,
			"Platform ID", i.OS.PlatformID,
			"CPE", i.OS.CPE,
		)

		if i.System != nil {
			format(12, true,
				"Arch", i.System.Arch,
				"Kernel", i.System.Kernel,
				"Machine ID", i.System.ID,
			)
		}
	} else if i.System != nil {
		format(12, true,
			"Name", i.System.Name,
			"Arch", i.System.Arch,
			"Kernel", i.System.Kernel,
			"Machine ID", i.System.ID,
		)
	}

	format(12, true, "Locale", os.Getenv("LANG"))

	if i.System != nil && i.System.ContainerEngine != "" {
		fmtc.NewLine()
		switch i.System.ContainerEngine {
		case "docker":
			format(12, true, "Container", fmtc.Sprintf("Yes {s}(Docker){!}"))
		case "docker+runsc":
			format(12, true, "Container", fmtc.Sprintf("Yes {s}(Docker+gVisor){!}"))
		case "podman":
			format(12, true, "Container", fmtc.Sprintf("Yes {s}(Podman){!}"))
		case "lxc":
			format(12, true, "Container", fmtc.Sprintf("Yes {s}(LXC){!}"))
		case "containerd":
			format(12, true, "Container", fmtc.Sprintf("Yes {s}(containerd){!}"))
		case "yandex":
			format(12, true, "Container", fmtc.Sprintf("Yes {s}(Yandex Serverless){!}"))
		}

		if i.System.ContainerCPUQuota > 0 || i.System.ContainerCPUQuotaUnlim {
			format(
				12, true, "CPU Quota", strutil.B(
					i.System.ContainerCPUQuotaUnlim,
					fmtc.Sprintf("{s}max{!}"),
					fmt.Sprintf("%g", i.System.ContainerCPUQuota),
				),
			)
		}

		if i.System.ContainerMemLimit > 0 || i.System.ContainerMemLimitUnlim {
			format(
				12, true, "Memory Limit", strutil.B(
					i.System.ContainerMemLimitUnlim,
					fmtc.Sprintf("{s}max{!}"),
					fmtutil.PrettySize(i.System.ContainerMemLimit, " "),
				),
			)
		}
	}
}

// printResourcesInfo prints resources info
func (i *Info) printResourcesInfo() {
	if i.Resources == nil {
		return
	}

	fmtutil.Separator(false, "RESOURCES")

	if len(i.Resources.CPU) > 0 {
		var procs, cores int

		for idx, p := range i.Resources.CPU {
			fmtc.Printf(
				"  {s-}%d.{!} %s {s}[ %dC × %dT → %d ]{!}\n",
				idx+1, p.Model, p.Cores, p.Threads, p.Cores*p.Threads,
			)
			procs++
			cores += p.Cores * p.Threads
		}

		fmtc.NewLine()

		format(10, true,
			"Processors", fmtutil.PrettyNum(procs),
			"Cores", fmtutil.PrettyNum(cores),
		)

		fmtc.NewLine()
	}

	if i.Resources.MemTotal > 0 {
		perc := (float64(i.Resources.MemUsed) / float64(i.Resources.MemTotal)) * 100.0

		format(6, true, "Memory", fmtc.Sprintf(
			"%s {s}/{!} %s {s-}(%s){!}",
			fmtutil.PrettySize(i.Resources.MemUsed, " "),
			fmtutil.PrettySize(i.Resources.MemTotal, " "),
			fmtutil.PrettyPerc(perc),
		))
	}

	if i.Resources.SwapTotal > 0 {
		perc := (float64(i.Resources.SwapUsed) / float64(i.Resources.SwapTotal)) * 100.0

		format(6, true, "Swap", fmtc.Sprintf(
			"%s {s}/{!} %s {s-}(%s){!}",
			fmtutil.PrettySize(i.Resources.SwapUsed, " "),
			fmtutil.PrettySize(i.Resources.SwapTotal, " "),
			fmtutil.PrettyPerc(perc),
		))
	} else {
		format(6, true, "Swap", "")
	}
}

// printKernelInfo prints kernel parameters
func (i *Info) printKernelInfo() {
	if i.Kernel.IsEmpty() {
		return
	}

	fmtutil.Separator(false, "KERNEL")

	keySize := getMaxKeySize(i.Kernel)

	for _, p := range i.Kernel {
		if mathutil.IsInt(p.Value) {
			vi, _ := strconv.Atoi(p.Value)
			format(keySize, true, p.Key, fmtutil.PrettyNum(vi))
		} else {
			format(keySize, true, p.Key, p.Value)
		}
	}
}

// printEnvVars prints environment variables
func (i *Info) printEnvVars() {
	if len(i.Env) == 0 {
		return
	}

	fmtutil.Separator(false, "ENVIRONMENT VARIABLES")

	size := getMaxKeySize(i.Env)

	for _, ev := range i.Env {
		format(size, true, ev.Key, ev.Value)
	}
}

// printPackagesInfo prints info about packages
func (i *Info) printPackagesInfo() {
	if i.Pkgs.IsEmpty() {
		return
	}

	fmtutil.Separator(false, "PACKAGES")

	size := getMaxAppNameSize(i.Pkgs)

	for _, p := range i.Pkgs {
		if p.Name == "" {
			continue
		}

		format(size, true, p.Name, p.Version)
	}
}

// printServicesInfo prints services info
func (i *Info) printServicesInfo() {
	if i.Services.IsEmpty() {
		return
	}

	fmtutil.Separator(false, "SERVICES")

	size := getMaxServiceNameSize(i.Services)

	for _, s := range i.Services {
		var status string

		switch s.Status {
		case STATUS_WORKS:
			status = "{g}works{!}"
		case STATUS_STOPPED:
			status = "{s}stopped{!}"
		}

		if s.IsEnabled {
			status += " {s-}(enabled){!}"
		}

		format(size, true, s.Name, fmtc.Sprint(status))
	}
}

// printAppsInfo prints info about applications
func (i *Info) printAppsInfo() {
	if i.Apps.IsEmpty() {
		return
	}

	fmtutil.Separator(false, "APPLICATIONS")

	size := getMaxAppNameSize(i.Apps)

	for _, a := range i.Apps {
		if a.Name == "" {
			continue
		}

		v := a.Version

		v = strings.ReplaceAll(v, "(", "{s}(")
		v = strings.ReplaceAll(v, ")", "){!}")

		format(size, true, a.Name, fmtc.Sprint(v))
	}
}

// printChecksInfo prints checks info
func (i *Info) printChecksInfo() {
	if i.Checks.IsEmpty() {
		return
	}

	fmtutil.Separator(false, "CHECKS")

	for _, c := range i.Checks {
		if c.Title == "" {
			continue
		}

		switch c.Status {
		case CHECK_OK:
			fmtc.Print("  {g}✔ {!}")
		case CHECK_SKIP:
			fmtc.Print("  {s-}——{!}")
		case CHECK_WARN:
			fmtc.Print("  {y}✖ {!}")
		case CHECK_ERROR:
			fmtc.Print("  {r}✖ {!}")
		}

		fmtc.Printf(" {*}%s{!}", c.Title)

		if c.Message == "" {
			fmtc.NewLine()
			continue
		}

		switch c.Status {
		case CHECK_OK, CHECK_SKIP:
			fmtc.Printfn(" {s}— {&}%s{!}", c.Message)
		case CHECK_WARN:
			fmtc.Printfn(" {s}— {y}{&}%s{!}", c.Message)
		case CHECK_ERROR:
			fmtc.Printfn(" {s}— {r}{&}%s{!}", c.Message)
		}
	}
}

// printNetworkInfo prints network info
func (i *Info) printNetworkInfo() {
	if i.Network == nil {
		return
	}

	fmtutil.Separator(false, "NETWORK")

	format(0, false,
		"Hostname", i.Network.Hostname,
		"Public IP", i.Network.PublicIP,
		"IP v4", strings.TrimLeft(fmtutil.Wrap(
			strings.Join(i.Network.IPv4, " "),
			strings.Repeat(" ", 13), 80,
		), " "),
		"IP v6", strings.TrimLeft(fmtutil.Wrap(
			strings.Join(i.Network.IPv6, " "),
			strings.Repeat(" ", 13), 80,
		), " "),
	)
}

// printFSInfo prints filesystem info
func (i *Info) printFSInfo() {
	if i.FS.IsEmpty() {
		return
	}

	fmtutil.Separator(false, "FILESYSTEM")

	size := getMaxDeviceNameSize(i.FS)

	for _, m := range i.FS {
		if m.Path == "" || m.Device == "" {
			continue
		}

		format(size, false, m.Device, fmtc.Sprintf(
			"%s {s}(%s){!} %s{s}/{!}%s {s-}(%s){!}",
			m.Path, m.Type, fmtutil.PrettySize(m.Used),
			fmtutil.PrettySize(m.Used+m.Free),
			fmtutil.PrettyPerc(mathutil.Perc(m.Used, m.Used+m.Free)),
		))
	}
}

// printDependencies prints used dependencies
func (i *Info) printDependencies() {
	if i.Deps.IsEmpty() {
		return
	}

	fmtutil.Separator(false, "DEPENDENCIES")

	for _, dep := range i.Deps {
		switch dep.Extra {
		case "":
			fmtc.Printfn(" {s}%8s{!}  %s", dep.Version, dep.Path)
		default:
			fmtc.Printfn(" {s}%8s{!}  %s {s-}(%s){!}", dep.Version, dep.Path, dep.Extra)
		}
	}
}

// ////////////////////////////////////////////////////////////////////////////////// //

// IsEmpty returns true if slice is empty
func (k EnvVars) IsEmpty() bool {
	if len(k) == 0 {
		return true
	}

	for _, kk := range k {
		if kk.Key != "" {
			return false
		}
	}

	return true
}

// IsEmpty returns true if slice is empty
func (f FSInfos) IsEmpty() bool {
	if len(f) == 0 {
		return true
	}

	for _, ff := range f {
		if ff.Path != "" {
			return false
		}
	}

	return true
}

// IsEmpty returns true if slice is empty
func (p Pkgs) IsEmpty() bool {
	if len(p) == 0 {
		return true
	}

	for _, pp := range p {
		if pp.Name != "" {
			return false
		}
	}

	return true
}

// IsEmpty returns true if slice is empty
func (s Services) IsEmpty() bool {
	if len(s) == 0 {
		return true
	}

	for _, ss := range s {
		if ss.Name != "" {
			return false
		}
	}

	return true
}

// IsEmpty returns true if slice is empty
func (d Deps) IsEmpty() bool {
	if len(d) == 0 {
		return true
	}

	for _, dd := range d {
		if dd.Path != "" {
			return false
		}
	}

	return true
}

// IsEmpty returns true if slice is empty
func (c Checks) IsEmpty() bool {
	if len(c) == 0 {
		return true
	}

	for _, cc := range c {
		if cc.Title != "" {
			return false
		}
	}

	return true
}

// ////////////////////////////////////////////////////////////////////////////////// //

// format formats and prints records
func format(size int, printEmpty bool, records ...string) {
	if size <= 0 {
		for i := 0; i < len(records); i += 2 {
			if records[i+1] == "" && !printEmpty {
				continue
			}

			size = max(size, len(records[i]))
		}
	}

	size++

	for i := 0; i < len(records); i += 2 {
		name, value := records[i]+":", records[i+1]

		if value == "" && printEmpty {
			fm := fmt.Sprintf("  {*}%%-%ds{!}  {s-}—{!}\n", size)
			fmtc.Printf(fm, name)
		} else if value != "" {
			fm := fmt.Sprintf("  {*}%%-%ds{!}  %%s\n", size)
			fmtc.Printf(fm, name, value)
		}
	}
}

// getHashColorBullet return bullet with color from hash
func getHashColorBullet(v string) string {
	if v == "" || fmtc.DisableColors || !fmtc.IsTrueColorSupported() {
		return ""
	}

	return fmtc.Sprintf(" {#" + strutil.Head(v, 6) + "}● {!}")
}

// getMaxKeySize returns max key size
func getMaxKeySize(vars []EnvVar) int {
	var size int

	for _, ev := range vars {
		size = max(size, len(ev.Key))
	}

	return size
}

// getMaxAppNameSize returns max package name size
func getMaxAppNameSize(apps []App) int {
	var size int

	for _, p := range apps {
		size = max(size, len(p.Name))
	}

	return size
}

// getMaxServiceNameSize returns max package name size
func getMaxServiceNameSize(apps []Service) int {
	var size int

	for _, s := range apps {
		size = max(size, len(s.Name))
	}

	return size
}

// getMaxDeviceNameSize returns max device name size
func getMaxDeviceNameSize(mounts []FSInfo) int {
	var size int

	for _, m := range mounts {
		size = max(size, len(m.Device))
	}

	return size
}
