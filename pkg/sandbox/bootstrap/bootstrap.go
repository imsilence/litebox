package bootstrap

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"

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
	if err := r.applyRlimit(config); err != nil {
		return fmt.Errorf("failed apply rlimit, err: %w", err)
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

func (r *bootstrap) applyRlimit(config Config) error {
	resources := map[int]int64{
		unix.RLIMIT_AS:       config.Rlimit.AS,
		unix.RLIMIT_MEMLOCK:  config.Rlimit.MemLock,
		unix.RLIMIT_NOFILE:   config.Rlimit.NOFile,
		unix.RLIMIT_NPROC:    config.Rlimit.NProc,
		unix.RLIMIT_RSS:      config.Rlimit.RSS,
		unix.RLIMIT_CORE:     config.Rlimit.Core,
		unix.RLIMIT_CPU:      config.Rlimit.CPU,
		unix.RLIMIT_DATA:     config.Rlimit.Data,
		unix.RLIMIT_FSIZE:    config.Rlimit.FSize,
		unix.RLIMIT_LOCKS:    config.Rlimit.Locks,
		unix.RLIMIT_MSGQUEUE: config.Rlimit.MsgQueue,
		//unix.RLIMIT_NICE:     config.Rlimit.Nice,
		//unix.RLIMIT_RTPRIO: config.Rlimit.RTPrio,
		unix.RLIMIT_RTTIME: config.Rlimit.RTTime,
		//unix.RLIMIT_SIGPENDING: config.Rlimit.SIGPending,
		unix.RLIMIT_STACK: config.Rlimit.Stack,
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
