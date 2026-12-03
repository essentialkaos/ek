// Package container provides methods for checking container engine info
package container

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"bufio"
	"os"
	"strings"
	"sync"
)

// ////////////////////////////////////////////////////////////////////////////////// //

const (
	DOCKER       = "docker"       // Docker (Moby)
	PODMAN       = "podman"       // Podman
	LXC          = "lxc"          // LXC
	CONTAINERD   = "containerd"   // containerd
	YANDEX       = "yandex"       // Yandex Serverless
	DOCKER_RUNSC = "docker+runsc" // Docker (Moby) + runsc (gVisor)
)

// ////////////////////////////////////////////////////////////////////////////////// //

// mountsFile is path to mounts file for init process
var mountsFile = "/proc/self/mounts"

// dockerEnv is path to env file inside a Docker container
var dockerEnv = "/.dockerenv"

// ////////////////////////////////////////////////////////////////////////////////// //

// engineCache cached engine info
var engineCache string

// once used to get engine once
var once sync.Once

// isK8s is set to true if we inside K8s pod container
var isK8s bool

// ////////////////////////////////////////////////////////////////////////////////// //

// GetEngine returns the name of the container engine if the process is running
// inside a container, or an empty string otherwise. The result is cached after
// the first call.
func GetEngine() string {
	once.Do(func() {
		engineCache = guessEngine(mountsFile)
	})

	return engineCache
}

// IsContainer returns true if the process is running inside a container
func IsContainer() bool {
	return GetEngine() != ""
}

// IsK8s returns true if the process is running inside a Kubernetes pod container
func IsK8s() bool {
	return GetEngine() != "" && isK8s
}

// ////////////////////////////////////////////////////////////////////////////////// //

// guessEngine tries to guess container engine based on information from /proc/self/mounts
func guessEngine(mountsPath string) string {
	isK8s = false

	fd, err := os.Open(mountsPath)

	if err != nil {
		return ""
	}

	defer fd.Close()

	_, dockerErr := os.Stat(dockerEnv)

	var (
		isYandex     bool
		isContainerd bool
		isLXC        bool
		isPodman     bool
		isDocker     bool
		runscHosts   bool
		runscHost    bool
	)

	s := bufio.NewScanner(fd)

	// Mounts file can contain very long lines (e.g. overlay mount with a lot
	// of layers), so we increase the default scanner buffer limit
	s.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for s.Scan() {
		line := s.Text()

		if strings.Contains(line, "kubernetes.io") {
			isK8s = true
		}

		switch {
		case strings.Contains(line, "overlay-container /function/code/rootfs"):
			isYandex = true
		case strings.HasPrefix(line, "overlay / ") &&
			strings.Contains(line, "io.containerd.snapshotter") &&
			dockerErr != nil:
			// Docker >= 29 (containerd image store) also uses io.containerd.snapshotter but creates /.dockerenv
			isContainerd = true
		case strings.Contains(line, "lxcfs "):
			isLXC = true
		case strings.Contains(line, "workdir=/var/lib/containers"):
			isPodman = true
		case dockerErr == nil &&
			(strings.Contains(line, "docker/overlay2") ||
				(strings.HasPrefix(line, "overlay / ") &&
					strings.Contains(line, "io.containerd.snapshotter"))):
			isDocker = true
		}

		if dockerErr == nil {
			if strings.Contains(line, "none /etc/hosts 9p") {
				runscHosts = true
			}

			if strings.Contains(line, "none /etc/hostname 9p") {
				runscHost = true
			}
		}
	}

	// Do not trust partial data if reading was interrupted
	if s.Err() != nil {
		return ""
	}

	switch {
	case isYandex:
		return YANDEX
	case isContainerd:
		return CONTAINERD
	case isLXC:
		return LXC
	case isPodman:
		return PODMAN
	case runscHosts && runscHost:
		return DOCKER_RUNSC
	case isDocker:
		return DOCKER
	}

	return ""
}
