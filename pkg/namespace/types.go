package namespace

import "fmt"

type Namespace struct {
	Cgroup, IPC, Mnt, Net, Pid, PidForChildren, Time, TimeForChildren, User, UTS string
}

func (ns Namespace) String() string {
	return fmt.Sprintf("Namespace {\n Cgroup: %s,\n IPC: %s,\n Mnt: %s,\n Net: %s,\n Pid: %s,\n PidForChildren: %s,\n Time: %s,\n TimeForChildren: %s,\n User: %s,\n UTS: %s\n}", ns.Cgroup, ns.IPC, ns.Mnt, ns.Net, ns.Pid, ns.PidForChildren, ns.Time, ns.TimeForChildren, ns.User, ns.UTS)
}
