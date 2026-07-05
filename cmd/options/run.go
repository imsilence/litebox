package options

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/containerd/cgroups/v3"
	"golang.org/x/sys/unix"

	"litebox/pkg/sandbox/runner"
	"litebox/pkg/sandbox/types"
	"litebox/pkg/value"

	"github.com/spf13/pflag"
)

type RunOption struct {
	Command string
	Timeout time.Duration

	Rootfs  string
	WorkDir string

	DisableCloneNewAll    bool
	DisableCloneNewCgroup bool
	DisableCloneNewIPC    bool
	DisableCloneNewMnt    bool
	DisableCloneNewNet    bool
	DisableCloneNewPid    bool
	DisableCloneNewTime   bool
	DisableCloneNewUser   bool
	DisableCloneNewUTC    bool

	DetectCgroupV2  bool
	UseCgroupV2     bool
	CgroupCpuWeight int
	CgroupCpuQuota  int
	CgroupCpuPeriod int

	CgroupMemMax  int
	CgroupSwapMax int

	CgroupPidsMax int

	Hostname   string
	Domainname string

	DisableRlimits   bool
	RlimitAS         int64
	RlimitMemLock    int64
	RlimitNOFile     int64
	RlimitNProc      int64
	RlimitRSS        int64
	RlimitCore       int64
	RlimitCPU        int64
	RlimitData       int64
	RlimitFSize      int64
	RlimitLocks      int64
	RlimitMsgQueue   int64
	RlimitNice       int64
	RlimitRTPrio     int64
	RlimitRTTime     int64
	RlimitSIGPending int64
	RlimitStack      int64

	SeccompPolicyFile  string
	LandlockPolicyFile string

	Mounts           []string
	ROMounts         []string
	DisableMountProc bool
	MountProcRW      bool
	ProcDir          string

	Verbose bool
}

func NewRunOption() *RunOption {
	return &RunOption{}
}

func (o *RunOption) AddFlags(flagSet *pflag.FlagSet) {
	fs := pflag.NewFlagSet("run", pflag.ExitOnError)

	fs.StringVarP(&o.Command, "cmd", "c", "/bin/id", "command")
	fs.DurationVarP(&o.Timeout, "timeout", "t", 5*time.Minute, "command timeout(0: no time limit )")

	fs.StringVarP(&o.Rootfs, "rootfs", "r", "", "rootfs directory")
	fs.StringVarP(&o.WorkDir, "workdir", "w", "/", "work directory")

	fs.BoolVarP(&o.DisableCloneNewAll, "disable_clone_newall", "", false, "disable clone new all namespace")
	fs.BoolVarP(&o.DisableCloneNewCgroup, "disable_clone_newcgroup", "", false, "disable clone new cgroup namespace")
	fs.BoolVarP(&o.DisableCloneNewIPC, "disable_clone_newipc", "", false, "disable clone new ipc namespace")
	fs.BoolVarP(&o.DisableCloneNewMnt, "disable_clone_newmnt", "", false, "disable clone new mnt namespace")
	fs.BoolVarP(&o.DisableCloneNewNet, "disable_clone_newnet", "", false, "disable clone new net namespace")
	fs.BoolVarP(&o.DisableCloneNewPid, "disable_clone_newpid", "", false, "disable clone new pid namespace")
	fs.BoolVarP(&o.DisableCloneNewTime, "disable_clone_newtime", "", false, "disable clone new time namespace")
	fs.BoolVarP(&o.DisableCloneNewUser, "disable_clone_newuser", "", false, "disable clone new user namespace")
	fs.BoolVarP(&o.DisableCloneNewUTC, "disable_clone_newutc", "", false, "disable clone new utc namespace")

	fs.BoolVarP(&o.DetectCgroupV2, "detect_cgroupv2", "", false, "detect cgroup v2")
	fs.BoolVarP(&o.UseCgroupV2, "use_cgroupv2", "", false, "use cgroup v2")
	fs.IntVarP(&o.CgroupCpuWeight, "cgroup_cpu_weight", "", 1000, "cgroup cpu weight")
	fs.IntVarP(&o.CgroupCpuQuota, "cgroup_cpu_quota", "", 100000, "cgroup cpu weight(us)")
	fs.IntVarP(&o.CgroupCpuPeriod, "cgroup_cpu_period", "", 100000, "cgroup cpu period(us)")
	fs.IntVarP(&o.CgroupMemMax, "cgroup_mem_max", "", 50*1024*1024, "cgroup mem max(bytes)")
	fs.IntVarP(&o.CgroupSwapMax, "cgroup_swap_max", "", 0, "cgroup swap max(bytes)")

	fs.StringVarP(&o.Hostname, "hostname", "", "litebox", "hostname")
	fs.StringVarP(&o.Domainname, "domainname", "", "litebox.com", "domainname")

	fs.BoolVarP(&o.DisableRlimits, "disable_rlimits", "", false, "disable rlimits")
	fs.Int64VarP(&o.RlimitAS, "rlimit_as", "", 1024*1024*1024, "rlimit virtual memory(bytes)")
	fs.Int64VarP(&o.RlimitMemLock, "rlimit_memlock", "", 65535*1024, "rlimit max locked memory(bytes)")
	fs.Int64VarP(&o.RlimitNOFile, "rlimit_nofile", "", 64, "rlimit open files")
	fs.Int64VarP(&o.RlimitNProc, "rlimit_nproc", "", 47583, "rlimit max user processes")
	fs.Int64VarP(&o.RlimitRSS, "rlimit_rss", "", 1024*1024*1024, "rlimit max memory size(bytes)")
	fs.Int64VarP(&o.RlimitCore, "rlimit_core", "", 0, "rlimit core file size(blocks)")

	fs.Int64VarP(&o.RlimitCPU, "rlimit_cpu", "", 600, "rlimit cpu time(s)")
	fs.Int64VarP(&o.RlimitData, "rlimit_data", "", -1, "rlimit data seg size(bytes)")

	fs.Int64VarP(&o.RlimitFSize, "rlimit_fsize", "", -1, "rlimit file size(blocks)")
	fs.Int64VarP(&o.RlimitLocks, "rlimit_locks", "", -1, "rlimit file locks")
	fs.Int64VarP(&o.RlimitMsgQueue, "rlimit_msgqueue", "", 819200, "rlimit POSIX message queues(bytes)")
	fs.Int64VarP(&o.RlimitNice, "rlimit_nice", "", 1, "rlimit scheduling priority")
	fs.Int64VarP(&o.RlimitRTPrio, "rlimit_rtprio", "", 0, "rlimit real-time priority")
	fs.Int64VarP(&o.RlimitRTTime, "rlimit_rttime", "", -1, "rlimit real-time non-blocking time(ms)")
	fs.Int64VarP(&o.RlimitSIGPending, "rlimit_sigpending", "", 65535, "rlimit pending signals")
	fs.Int64VarP(&o.RlimitStack, "rlimit_stack", "", 8192*1024, "rlimit stack size(bytes)")

	fs.StringVarP(&o.SeccompPolicyFile, "seccomp_poilcy", "", "./etc/seccomp.yaml", "seccomp policy file")
	fs.StringVarP(&o.LandlockPolicyFile, "landlock_policy", "", "./etc/landlock.json", "landlock policy file")

	fs.StringSliceVarP(&o.Mounts, "mount", "m", nil, "mount dir(source:target:fstype:options)")
	fs.StringSliceVarP(&o.ROMounts, "bindmount_ro", "", nil, "mount dir(source:target:fstype:options)")

	fs.BoolVarP(&o.DisableMountProc, "disable_mount_proc", "", false, "disable mount process")
	fs.BoolVarP(&o.MountProcRW, "mount_proc_rw", "", false, "mount process r/w mode")
	fs.StringVarP(&o.ProcDir, "proc_dir", "", "/proc", "proc directory path")

	fs.BoolVarP(&o.Verbose, "verbose", "v", false, "verbose")
	flagSet.AddFlagSet(fs)
}

func (o *RunOption) Validate() []error {
	return nil
}

func (o *RunOption) ToConfig(args []string) (runner.Config, error) {
	seccompPolicy, err := o.loadSeccompPolicy()
	if err != nil {
		return runner.Config{}, fmt.Errorf("failed load seccomp policy, err: %w", err)
	}
	landlockPolicy, err := o.loadLandlockPolicy()
	if err != nil {
		return runner.Config{}, fmt.Errorf("failed load landlock policy, err: %w", err)
	}
	mounts, err := o.parseMounts()
	if err != nil {
		return runner.Config{}, fmt.Errorf("failed parse mounts, err: %w", err)
	}

	return runner.Config{
		Command: o.Command,
		Args:    args,
		Timeout: o.Timeout,

		Rootfs:  o.Rootfs,
		WorkDir: o.WorkDir,

		Namespaces: types.Namespaces{
			CloneNewCgroup: !o.DisableCloneNewAll && !o.DisableCloneNewCgroup,
			CloneNewIPC:    !o.DisableCloneNewAll && !o.DisableCloneNewIPC,
			CloneNewMnt:    !o.DisableCloneNewAll && !o.DisableCloneNewMnt,
			CloneNewNet:    !o.DisableCloneNewAll && !o.DisableCloneNewMnt,
			CloneNewPid:    !o.DisableCloneNewAll && !o.DisableCloneNewPid,
			CloneNewTime:   !o.DisableCloneNewAll && !o.DisableCloneNewTime,
			CloneNewUser:   !o.DisableCloneNewAll && !o.DisableCloneNewUser,
			CloneNewUTC:    !o.DisableCloneNewAll && !o.DisableCloneNewUTC,
		},
		Cgroups: runner.Cgroups{
			Enable:    o.DetectCgroupV2 && cgroups.Mode() == cgroups.Unified || o.UseCgroupV2,
			CpuWeight: o.CgroupCpuWeight,
			CpuQuota:  o.CgroupCpuQuota,
			CpuPeriod: o.CgroupCpuPeriod,

			MemMax:  o.CgroupMemMax,
			SwapMax: o.CgroupSwapMax,
			PidsMax: o.CgroupPidsMax,
		},
		OS: types.OS{
			Hostname:   o.Hostname,
			Domainname: o.Domainname,
		},
		Rlimit: types.Rlimit{
			AS:         value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitAS),
			MemLock:    value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitMemLock),
			NOFile:     value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitNOFile),
			NProc:      value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitNProc),
			RSS:        value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitRSS),
			Core:       value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitCore),
			CPU:        value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitCPU),
			Data:       value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitData),
			FSize:      value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitFSize),
			Locks:      value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitLocks),
			MsgQueue:   value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitMsgQueue),
			Nice:       value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitNice),
			RTPrio:     value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitRTPrio),
			RTTime:     value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitRTTime),
			SIGPending: value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitSIGPending),
			Stack:      value.Ternary(o.DisableRlimits, types.Ulimit, o.RlimitStack),
		},
		SeccompPolicy:  seccompPolicy,
		LandLockPolicy: landlockPolicy,
		Mounts:         mounts,
		Verbose:        o.Verbose,
	}, nil
}

func (o *RunOption) loadSeccompPolicy() (string, error) {
	if o.SeccompPolicyFile == "" {
		return "", nil
	}
	policy, err := os.ReadFile(o.SeccompPolicyFile)
	if err != nil {
		return "", fmt.Errorf("failed read seccomp policy file, err: %v", err)
	}

	return string(policy), nil
}

func (o *RunOption) loadLandlockPolicy() (types.LandLockPolicy, error) {
	var policy types.LandLockPolicy
	if o.LandlockPolicyFile == "" {
		return policy, nil
	}
	bytes, err := os.ReadFile(o.LandlockPolicyFile)
	if err != nil {
		return policy, fmt.Errorf("failed read landlock policy file, err: %v", err)
	}
	if err := json.Unmarshal(bytes, &policy); err != nil {
		return policy, fmt.Errorf("failed unmarshall landlock policy, err: %w", err)
	}

	return policy, nil
}

func (o *RunOption) parseMounts() ([]types.Mount, error) {
	var mounts []types.Mount
	if !o.DisableMountProc {
		mounts = append(mounts, types.NewProcMount(o.ProcDir, !o.MountProcRW))
	}
	for _, text := range o.Mounts {
		mount, err := o.parseMountDir(text, false, "", "")
		if err != nil {
			return mounts, err
		}
		mounts = append(mounts, mount)
	}
	for _, text := range o.ROMounts {
		mount, err := o.parseMountDir(text, true, "", "")
		if err != nil {
			return mounts, err
		}
		mounts = append(mounts, mount)
	}
	return mounts, nil
}

func (o *RunOption) parseMount(mount string, readOnly bool, defaultFsType string, defaultOpts string, flags uintptr) (types.Mount, error) {
	seqs := strings.SplitN(mount, ":", 4)
	if len(seqs) < 2 {
		return types.Mount{}, fmt.Errorf("invalid mount format: %s", mount)
	}
	source := value.Index(seqs, 0, "")
	target := value.Index(seqs, 1, "")
	fstype := value.Index(seqs, 2, defaultFsType)
	opts := value.Index(seqs, 3, defaultOpts)
	return types.NewMount(source, target, fstype, flags, opts, readOnly), nil
}

func (o *RunOption) parseMountDir(mount string, readOnly bool, defaultFsType string, defaultOpts string) (types.Mount, error) {
	seqs := strings.SplitN(mount, ":", 4)
	if len(seqs) < 2 {
		return types.Mount{}, fmt.Errorf("invalid mount format: %s", mount)
	}
	source := value.Index(seqs, 0, "")
	target := value.Index(seqs, 1, "")
	fstype := value.Index(seqs, 2, defaultFsType)
	opts := value.Index(seqs, 3, defaultOpts)
	flags := uintptr(unix.MS_BIND | unix.MS_REC)
	return types.NewMount(source, target, fstype, flags, opts, readOnly), nil
}

func (o *RunOption) parseMountFile(mount string, readOnly bool, defaultFsType string, defaultOpts string) (types.Mount, error) {
	seqs := strings.SplitN(mount, ":", 4)
	if len(seqs) < 2 {
		return types.Mount{}, fmt.Errorf("invalid mount format: %s", mount)
	}
	source := value.Index(seqs, 0, "")
	target := value.Index(seqs, 1, "")
	fstype := value.Index(seqs, 2, defaultFsType)
	opts := value.Index(seqs, 3, defaultOpts)
	flags := uintptr(unix.MS_REC)
	return types.NewMount(source, target, fstype, flags, opts, readOnly), nil
}
