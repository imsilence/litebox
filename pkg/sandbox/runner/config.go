package runner

import (
	"syscall"
	"time"

	"github.com/containerd/cgroups/v3/cgroup2"

	"litebox/pkg/types"
)

type Config struct {
	Command string
	Args    []string
	Timeout time.Duration

	WorkDir string

	Namespaces Namespaces

	Cgroups Cgroups

	Verbose bool
}

func (c Config) Complete() (Runner, error) {
	return NewRunner(c), nil
}

type Namespaces struct {
	CloneNewCgroup bool
	CloneNewIPC    bool
	CloneNewMnt    bool
	CloneNewNet    bool
	CloneNewPid    bool
	CloneNewTime   bool
	CloneNewUser   bool
	CloneNewUTC    bool
}

func (ns Namespaces) ToCloneFlags() uintptr {
	var flags uintptr
	if ns.CloneNewCgroup {
		flags |= syscall.CLONE_NEWCGROUP
	}
	if ns.CloneNewIPC {
		flags |= syscall.CLONE_NEWIPC
	}
	if ns.CloneNewMnt {
		flags |= syscall.CLONE_NEWNS
	}
	if ns.CloneNewNet {
		flags |= syscall.CLONE_NEWNET
	}
	if ns.CloneNewPid {
		flags |= syscall.CLONE_NEWPID
	}
	if ns.CloneNewTime {
		flags |= syscall.CLONE_NEWTIME
	}
	if ns.CloneNewUser {
		flags |= syscall.CLONE_NEWUSER
	}
	if ns.CloneNewUTC {
		flags |= syscall.CLONE_NEWUTS
	}
	return flags
}

type Cgroups struct {
	Enable bool

	CpuWeight int
	CpuQuota  int
	CpuPeriod int

	MemMax  int
	SwapMax int

	PidsMax int
}

func (c Cgroups) ToResources() *cgroup2.Resources {
	cpu := &cgroup2.CPU{}
	if c.CpuWeight > 0 {
		cpu.Weight = types.Ptr(uint64(c.CpuWeight))
	}
	if c.CpuPeriod > 0 {
		var quota *int64
		if c.CpuQuota > 0 {
			quota = types.Ptr(int64(c.CpuQuota))
		}
		cpu.Max = cgroup2.NewCPUMax(quota, types.Ptr(uint64(c.CpuPeriod)))
	}

	mem := &cgroup2.Memory{}
	if c.MemMax > 0 {
		mem.Max = types.Ptr(int64(c.MemMax))
		mem.High = types.Ptr(int64(float64(c.MemMax) * 0.8))
	}
	if c.SwapMax >= 0 {
		mem.Swap = types.Ptr(int64(c.SwapMax))
	}
	pids := &cgroup2.Pids{}
	if c.PidsMax > 0 {
		pids.Max = int64(c.PidsMax)
	}
	return &cgroup2.Resources{
		CPU:    cpu,
		Memory: mem,
		Pids:   pids,
	}
}
