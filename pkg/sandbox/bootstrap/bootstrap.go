package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/elastic/go-seccomp-bpf"
	"github.com/elastic/go-ucfg/yaml"
	"github.com/landlock-lsm/go-landlock/landlock"
	"golang.org/x/sys/unix"

	"litebox/pkg/constants"
	"litebox/pkg/env"
	"litebox/pkg/log"
	"litebox/pkg/process"
	"litebox/pkg/rlimit"
	"litebox/pkg/sandbox/types"
)

type Bootstrap interface {
	RunUtil(context.Context) error
}

type bootstrap struct {
	config *Config
}

func NewBootstrap(config Config) Bootstrap {
	return &bootstrap{
		config: &config,
	}
}

func (r *bootstrap) RunUtil(ctx context.Context) error {
	runtime.GOMAXPROCS(1)
	runtime.LockOSThread()

	initSocketPairFD, err := env.Int(constants.InitSocketPairFD)
	if err != nil {
		return fmt.Errorf("failed get init socket pair fd, err: %w", err)
	}

	initSocketPair := os.NewFile(uintptr(initSocketPairFD), "init")
	defer func() {
		_ = initSocketPair.Close()
	}()

	var config Config
	if err := json.NewDecoder(initSocketPair).Decode(&config); err != nil {
		return fmt.Errorf("failed read bootstrap config, err: %w", err)
	}

	log.Debug("bootstrap config: %#v", config)
	cmdFile, err := exec.LookPath(config.Command)
	if err != nil {
		return fmt.Errorf("failed get cmd file, err: %w", err)
	}

	if err := r.setupMount(config); err != nil {
		return fmt.Errorf("failed mount dirs, err: %w", err)
	}

	if err := r.pivotRoot(config); err != nil {
		return fmt.Errorf("failed pivotRoot, err: %w", err)
	}

	if err := r.applyUTC(config); err != nil {
		return fmt.Errorf("failed apply UTC config, err: %w", err)
	}

	if config.WorkDir != "" {
		if err := os.Chdir(config.WorkDir); err != nil {
			return fmt.Errorf("failed chdir, err: %w", err)
		}
	}

	if err := r.applyRlimit(config.Rlimit); err != nil {
		return fmt.Errorf("failed apply rlimit, err: %w", err)
	}

	if err := r.applySeccomp(config.SeccompPolicy); err != nil {
		return fmt.Errorf("failed apply seccomp, err: %w", err)
	}

	//if err := r.applyLandLock(config.LandLockPolicy); err != nil {
	//	return fmt.Errorf("failed apply landlock, err: %w", err)
	//}

	process.TraceSelf()
	err = unix.Exec(cmdFile, append([]string{config.Command}, config.Args...), os.Environ())
	log.Debug("command finished")
	return err
}

func (r *bootstrap) applyUTC(config Config) error {
	if config.Namespaces.CloneNewUTC {
		if config.OS.Hostname != "" {
			if err := unix.Sethostname([]byte(config.OS.Hostname)); err != nil {
				return fmt.Errorf("failed set hostname, err: %w", err)
			}
		}
		if config.OS.Domainname != "" {
			if err := unix.Setdomainname([]byte(config.OS.Domainname)); err != nil {
				return fmt.Errorf("failed set domainname, err: %w", err)
			}
		}
	}

	return nil
}

func (r *bootstrap) applyRlimit(limits types.Rlimit) error {
	resources := map[int]int64{
		unix.RLIMIT_AS:       limits.AS,
		unix.RLIMIT_MEMLOCK:  limits.MemLock,
		unix.RLIMIT_NOFILE:   limits.NOFile,
		unix.RLIMIT_NPROC:    limits.NProc,
		unix.RLIMIT_RSS:      limits.RSS,
		unix.RLIMIT_CORE:     limits.Core,
		unix.RLIMIT_CPU:      limits.CPU,
		unix.RLIMIT_DATA:     limits.Data,
		unix.RLIMIT_FSIZE:    limits.FSize,
		unix.RLIMIT_LOCKS:    limits.Locks,
		unix.RLIMIT_MSGQUEUE: limits.MsgQueue,
		//unix.RLIMIT_NICE:     limits.Nice,
		//unix.RLIMIT_RTPRIO: limits.RTPrio,
		unix.RLIMIT_RTTIME: limits.RTTime,
		//unix.RLIMIT_SIGPENDING: limits.SIGPending,
		unix.RLIMIT_STACK: limits.Stack,
	}

	var errs []error
	for resource, value := range resources {
		if err := r.applyResourceRlimit(resource, value, types.RlimitText(resource)); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (r *bootstrap) applyResourceRlimit(resource int, value int64, name string) error {
	if value < 0 {
		return nil
	}
	if err := rlimit.SetRlimit(resource, uint64(value)); err != nil {
		return fmt.Errorf("failed set %s, err: %v", name, err)
	}
	return nil
}

func (r *bootstrap) applySeccomp(seccompPolicy string) error {
	if seccompPolicy == "" {
		return nil
	}
	conf, err := yaml.NewConfig([]byte(seccompPolicy))
	if err != nil {
		return fmt.Errorf("failed load seccomp policy file, err: %w", err)
	}

	var policy seccomp.Policy
	if err = conf.Unpack(&policy); err != nil {
		return fmt.Errorf("failed unmarshal seccomp policy file, err: %w", err)
	}

	filter := seccomp.Filter{
		NoNewPrivs: true,
		Flag:       seccomp.FilterFlagTSync,
		Policy:     policy,
	}
	return seccomp.LoadFilter(filter)
}

func (r *bootstrap) applyLandLock(policy types.LandLockPolicy) error {
	return landlock.V6.Restrict(policy.ToRules()...)
}

func (r *bootstrap) pivotRoot(config Config) error {
	if !config.Namespaces.CloneNewMnt || config.Rootfs == "" || config.Rootfs == "/" {
		return nil
	}
	// 1. 把当前根的挂载传播改成 private, 防止泄漏到宿主机
	if err := unix.Mount("", "/", "", unix.MS_REC|unix.MS_PRIVATE, ""); err != nil {
		return fmt.Errorf("failed set private rootfs(oldroot), err: %w", err)
	}

	// 2. bind mount rootfs 到自身: 绕过new_root必须是独立挂载点
	if err := unix.Mount(config.Rootfs, config.Rootfs, "", unix.MS_BIND|unix.MS_REC, ""); err != nil {
		return fmt.Errorf("failed bind mount rootfs(newroot), root: %w", err)
	}

	// 3. 准备 put_old 目录(必须是 newroot 的子目录)
	putOld := filepath.Join(config.Rootfs, ".pivot_root")
	if err := os.MkdirAll(putOld, 0700); err != nil {
		return fmt.Errorf("failed mkdir oldroot, err: %w", err)
	}

	// 4. 调用 pivot_root
	if err := unix.PivotRoot(config.Rootfs, putOld); err != nil {
		return fmt.Errorf("failed call pivot_root, err: %w", err)
	}

	// 5. 切工作目录到新根（pivot_root 不改变 cwd）
	if err := os.Chdir("/"); err != nil {
		return fmt.Errorf("failed chdir newroot, err: %w", err)
	}

	// 6. 卸掉旧根（现在挂在 /.pivot_root）
	putOld = "/.pivot_root"
	if err := unix.Unmount(putOld, unix.MNT_DETACH); err != nil {
		return fmt.Errorf("failed umount oldroot, err: %w", err)
	}
	// 7. 清理空目录
	return os.RemoveAll(putOld)
}

func (r *bootstrap) setupMount(config Config) error {
	if !config.Namespaces.CloneNewMnt || config.Rootfs == "" || config.Rootfs == "/" {
		return nil
	}
	for _, mount := range config.Mounts {
		target := filepath.Join(config.Rootfs, mount.Target)
		if err := os.MkdirAll(target, 0755); err != nil {
			log.Error("failed mkdir: %s, err: %v", mount.Target, err)
		} else {
			log.Debug("mkdir: %s", target)
		}

		if mount.Flags&unix.MS_BIND != 0 {
			if err := unix.Mount(mount.Source, target, mount.FsType, mount.Flags, mount.Opts); err != nil {
				return fmt.Errorf("failed mount dir: %s, err: %w", mount.Target, err)
			}
			if mount.Readonly {
				if err := unix.Mount(mount.Source, target, mount.FsType, unix.MS_REMOUNT|unix.MS_RDONLY|mount.Flags, mount.Opts); err != nil {
					return fmt.Errorf("failed mount readonly dir: %s, err: %w", mount.Target, err)
				}
				log.Debug("mount readonly dir: %s", mount.Target)
			} else {
				log.Debug("mount dir: %s", mount.Target)
			}
		} else {
			if err := unix.Mount(mount.Source, target, mount.FsType, mount.Flags, mount.Opts); err != nil {
				return fmt.Errorf("failed mount file: %s, err: %w", mount.Target, err)
			} else {
				log.Debug("mount file: %s", mount.Target)
			}
		}
	}
	return nil
}
