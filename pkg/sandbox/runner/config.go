package runner

import (
	"time"

	"github.com/containerd/cgroups/v3/cgroup2"

	"litebox/pkg/convert"
	"litebox/pkg/sandbox/types"
)

type Config struct {
	Command string
	Args    []string
	Timeout time.Duration

	WorkDir string

	Namespaces types.Namespaces

	Cgroups Cgroups

	OS types.OS

	Verbose bool
}

func (c Config) Complete() (Runner, error) {
	return NewRunner(c), nil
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
		cpu.Weight = convert.Ptr(uint64(c.CpuWeight))
	}
	if c.CpuPeriod > 0 {
		var quota *int64
		if c.CpuQuota > 0 {
			quota = convert.Ptr(int64(c.CpuQuota))
		}
		cpu.Max = cgroup2.NewCPUMax(quota, convert.Ptr(uint64(c.CpuPeriod)))
	}

	mem := &cgroup2.Memory{}
	if c.MemMax > 0 {
		mem.Max = convert.Ptr(int64(c.MemMax))
		mem.High = convert.Ptr(int64(float64(c.MemMax) * 0.8))
	}
	if c.SwapMax >= 0 {
		mem.Swap = convert.Ptr(int64(c.SwapMax))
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
