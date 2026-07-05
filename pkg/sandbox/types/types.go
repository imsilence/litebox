package types

import (
	"syscall"

	"github.com/landlock-lsm/go-landlock/landlock"
	"golang.org/x/sys/unix"
)

const (
	Ulimit int64 = -1
)

var (
	limits = map[int]string{
		unix.RLIMIT_AS:         "Rlimit.AS",
		unix.RLIMIT_MEMLOCK:    "Rlimit.MemLock",
		unix.RLIMIT_NOFILE:     "Rlimit.NOFile",
		unix.RLIMIT_NPROC:      "Rlimit.NProc",
		unix.RLIMIT_RSS:        "Rlimit.RSS",
		unix.RLIMIT_CORE:       "Rlimit.Core",
		unix.RLIMIT_CPU:        "Rlimit.CPU",
		unix.RLIMIT_DATA:       "Rlimit.Data",
		unix.RLIMIT_FSIZE:      "Rlimit.FSize",
		unix.RLIMIT_LOCKS:      "Rlimit.Locks",
		unix.RLIMIT_MSGQUEUE:   "Rlimit.MsgQueue",
		unix.RLIMIT_NICE:       "Rlimit.Nice",
		unix.RLIMIT_RTPRIO:     "Rlimit.RTPrio",
		unix.RLIMIT_RTTIME:     "Rlimit.RTTime",
		unix.RLIMIT_SIGPENDING: "Rlimit.SIGPending",
		unix.RLIMIT_STACK:      "Rlimit.Stack",
	}
)

type OS struct {
	Hostname   string
	Domainname string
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

type Rlimit struct {
	AS         int64
	MemLock    int64
	NOFile     int64
	NProc      int64
	RSS        int64
	Core       int64
	CPU        int64
	Data       int64
	FSize      int64
	Locks      int64
	MsgQueue   int64
	Nice       int64
	RTPrio     int64
	RTTime     int64
	SIGPending int64
	Stack      int64
}

func RlimitText(resource int) string {
	return limits[resource]
}

type LandLockPolicy struct {
	RODirs      []string `json:"ro_dirs"`
	RWDirs      []string `json:"rw_dirs"`
	ROFiles     []string `json:"ro_files"`
	RWFiles     []string `json:"rw_files"`
	BindTCPs    []uint16 `json:"bind_tcps"`
	ConnectTCPs []uint16 `json:"connect_tcps"`
}

func (p LandLockPolicy) ToRules() []landlock.Rule {
	var rules []landlock.Rule
	if len(p.RODirs) != 0 {
		rules = append(rules, landlock.RODirs(p.RODirs...))
	}
	if len(p.RWDirs) != 0 {
		rules = append(rules, landlock.RWDirs(p.RWDirs...))
	}
	if len(p.ROFiles) != 0 {
		rules = append(rules, landlock.ROFiles(p.ROFiles...))
	}
	if len(p.RWFiles) != 0 {
		rules = append(rules, landlock.RWFiles(p.RWFiles...))
	}
	if len(p.BindTCPs) != 0 {
		for _, port := range p.BindTCPs {
			rules = append(rules, landlock.BindTCP(port))
		}
	}
	if len(p.ConnectTCPs) != 0 {
		for _, port := range p.ConnectTCPs {
			rules = append(rules, landlock.ConnectTCP(port))
		}
	}
	return rules
}

type Mount struct {
	Source string
	Target string

	FsType string
	Flags  uintptr

	Opts     string
	Readonly bool
}

func NewMount(Source, Target, FsType string, Flags uintptr, Opts string, Readonly bool) Mount {
	return Mount{
		Source:   Source,
		Target:   Target,
		FsType:   FsType,
		Flags:    Flags,
		Opts:     Opts,
		Readonly: Readonly,
	}
}

func NewReadOnlyMount(Source, Target, FsType string, Flags uintptr) Mount {
	return NewMount(Source, Target, FsType, Flags, "", true)
}

func NewTmpfsMount(Target string, Data string) Mount {
	return NewMount("tmpfs", Target, "tmpfs", 0, "", false)
}

func NewProcMount(Target string, Readonly bool) Mount {
	return NewMount("proc", Target, "proc", 0, "", Readonly)
}

func NewSysFsMount(Target string) Mount {
	return NewMount("sysfs", Target, "sysfs", 0, "", false)
}

func NewOverlayFSMount(Target string) Mount {
	// lowerdir=只读层, upperdir=可写层, workdir=工作目录
	opts := "lowerdir=/layers/base,upperdir=/layers/upper,workdir=/layers/work"
	return NewMount("overlayfs", Target, "overlayfs", 0, opts, false)
}
