package types

import "syscall"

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
