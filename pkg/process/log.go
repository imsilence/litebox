package process

import (
	"os"

	"kernel.org/pub/linux/libs/security/libcap/cap"

	"litebox/pkg/log"
	"litebox/pkg/namespace"
	"litebox/pkg/rlimit"
)

func TraceSelf() {
	log.Debug("===== start process trace =====")
	if wd, err := os.Getwd(); err == nil {
		log.Debug("workdir: %s", wd)
	} else {
		log.Debug("failed workdir, err: %v", err)
	}
	log.Debug("pid: %#v", os.Getpid())
	log.Debug("ppid: %#v", os.Getppid())
	log.Debug("uid: %#v", os.Getuid())
	log.Debug("gid: %#v", os.Getgid())
	log.Debug("euid: %#v", os.Geteuid())
	log.Debug("egid: %#v", os.Getegid())
	log.Debug("env: %#v", os.Environ())
	if ns, err := namespace.Self(); err == nil {
		log.Debug("namespace: %s", ns)
	} else {
		log.Debug("failed get namespace, err: %v", err)
	}
	if limit, err := rlimit.Current(); err == nil {
		log.Debug("rlimit: %s", limit)
	} else {
		log.Debug("failed get rlimit, err: %v", err)
	}
	log.Debug("capability: %v", cap.GetProc())
	log.Debug("===== end process trace =====")
}
