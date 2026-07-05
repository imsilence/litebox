package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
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

	if err := r.applyLandLock(config.LandLockPolicy); err != nil {
		return fmt.Errorf("failed apply landlock, err: %w", err)
	}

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
