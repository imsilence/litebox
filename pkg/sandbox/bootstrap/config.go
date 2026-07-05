package bootstrap

import (
	"litebox/pkg/sandbox/types"
)

type Config struct {
	Command string
	Args    []string

	Rootfs  string
	WorkDir string

	Namespaces     types.Namespaces
	OS             types.OS
	Rlimit         types.Rlimit
	SeccompPolicy  string
	LandLockPolicy types.LandLockPolicy

	Mounts []types.Mount

	Verbose bool
}

func (c Config) Complete() (Bootstrap, error) {
	return NewBootstrap(c), nil
}
