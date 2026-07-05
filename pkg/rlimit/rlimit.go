package rlimit

import "golang.org/x/sys/unix"

var (
	resources = []int{
		unix.RLIMIT_AS,         // 0x9
		unix.RLIMIT_MEMLOCK,    // 0x8
		unix.RLIMIT_NOFILE,     // 0x7
		unix.RLIMIT_NPROC,      // 0x6
		unix.RLIMIT_RSS,        // 0x5
		unix.RLIMIT_CORE,       // 0x4
		unix.RLIMIT_CPU,        // 0x0
		unix.RLIMIT_DATA,       // 0x2
		unix.RLIMIT_FSIZE,      // 0x1
		unix.RLIMIT_LOCKS,      // 0xa
		unix.RLIMIT_MSGQUEUE,   // 0xc
		unix.RLIMIT_NICE,       // 0xd
		unix.RLIMIT_RTPRIO,     // 0xe
		unix.RLIMIT_RTTIME,     // 0xf
		unix.RLIMIT_SIGPENDING, // 0xb
		unix.RLIMIT_STACK,      // 0x3
	}
)

func Current() (Rlimit, error) {
	limits := make(map[int]unix.Rlimit)
	for _, resource := range resources {
		rlimit, err := GetRlimit(resource)
		if err != nil {
			return Rlimit{}, err
		}
		limits[resource] = rlimit
	}
	return Rlimit{
		AS:         limits[unix.RLIMIT_AS],
		MemLock:    limits[unix.RLIMIT_MEMLOCK],
		NOFile:     limits[unix.RLIMIT_NOFILE],
		NProc:      limits[unix.RLIMIT_NPROC],
		RSS:        limits[unix.RLIMIT_RSS],
		Core:       limits[unix.RLIMIT_CORE],
		CPU:        limits[unix.RLIMIT_CPU],
		Data:       limits[unix.RLIMIT_DATA],
		FSize:      limits[unix.RLIMIT_FSIZE],
		Locks:      limits[unix.RLIMIT_LOCKS],
		MsgQueue:   limits[unix.RLIMIT_MSGQUEUE],
		Nice:       limits[unix.RLIMIT_NICE],
		RTPrio:     limits[unix.RLIMIT_RTPRIO],
		RTTime:     limits[unix.RLIMIT_RTTIME],
		SIGPending: limits[unix.RLIMIT_SIGPENDING],
		Stack:      limits[unix.RLIMIT_STACK],
	}, nil
}

func GetRlimit(resource int) (unix.Rlimit, error) {
	var rlimit unix.Rlimit
	err := unix.Getrlimit(resource, &rlimit)
	return rlimit, err
}

func SetRlimit(resource int, value uint64) error {
	rlimit := unix.Rlimit{Cur: value, Max: value}
	return unix.Setrlimit(resource, &rlimit)
}
