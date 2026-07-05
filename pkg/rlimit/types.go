package rlimit

import (
	"fmt"

	"golang.org/x/sys/unix"
)

type Rlimit struct {
	AS         unix.Rlimit // 0x9
	MemLock    unix.Rlimit // 0x8
	NOFile     unix.Rlimit // 0x7
	NProc      unix.Rlimit // 0x6
	RSS        unix.Rlimit // 0x5
	Core       unix.Rlimit // 0x4
	CPU        unix.Rlimit // 0x0
	Data       unix.Rlimit // 0x2
	FSize      unix.Rlimit // 0x1
	Locks      unix.Rlimit // 0xa
	MsgQueue   unix.Rlimit // 0xc
	Nice       unix.Rlimit // 0xd
	RTPrio     unix.Rlimit // 0xe
	RTTime     unix.Rlimit // 0xf
	SIGPending unix.Rlimit // 0xb
	Stack      unix.Rlimit // 0x3
}

func (r Rlimit) String() string {
	return fmt.Sprintf("Rlimit {\n AS: %v,\n MemLock: %v,\n NOFile: %v,\n NProc: %v,\n RSS: %v,\n Core: %v,\n CPU: %v,\n Data: %v,\n FSize: %v,\n Locks: %v,\n MsgQueue: %v,\n Nice: %v,\n RTPrio: %v,\n RTTime: %v,\n SIGPending: %v,\n Stack: %v\n}", r.AS, r.MemLock, r.NOFile, r.NProc, r.RSS, r.Core, r.CPU, r.Data, r.FSize, r.Locks, r.MsgQueue, r.Nice, r.RTPrio, r.RTTime, r.SIGPending, r.Stack)
}
