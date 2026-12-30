package container

import (
	"io"
)

// A Factory to create and manage container.
type Factory interface {
	Create(image string, opts *ContainerOptions) (ContainerID, bool, bool, error)
	CopyToContainer(ContainerID, io.Reader, string) error
	Start(ContainerID) error
	Destroy(ContainerID) error
	HasImage(string) bool
	PullImage(string) (string, bool, error)
	GetIPAddress(ContainerID) (string, error)
	GetMemoryMB(id ContainerID) (int64, error)
	GetLog(id ContainerID) (string, error)
	GetImageArchitectures(string) ([]string, error)
	GetImageDigest(string) (string, error)
	GetImageIdByContainerId(containerId ContainerID) (string, error)
	DeleteImage(imageId string) error
}

// ContainerOptions contains options for container creation.
type ContainerOptions struct {
	Cmd      []string
	Env      []string
	MemoryMB int64
	CPUQuota float64
}

type ContainerID = string

type Container struct {
	ID               ContainerID
	Image            string
	RequestsCount    int16
	ExpirationTime   int64
	LRegistryHit     bool
	ImageFromStorage bool
}

// cf is the container factory for the node
var cf Factory

func GetFactory() Factory {
	return cf
}
