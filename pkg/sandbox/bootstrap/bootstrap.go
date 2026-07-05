package bootstrap

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"golang.org/x/sys/unix"

	"litebox/pkg/constants"
	"litebox/pkg/env"
	"litebox/pkg/log"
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
		log.Error("failed get init socket pair fd, err: %v", err)
		return fmt.Errorf("failed get init socket pair fd, err: %w", err)
	}

	initSocketPair := os.NewFile(uintptr(initSocketPairFD), "init")
	defer func() {
		_ = initSocketPair.Close()
	}()

	var config Config
	if err := json.NewDecoder(initSocketPair).Decode(&config); err != nil {
		log.Error("failed read bootstrap config, err: %v", err)
		return fmt.Errorf("failed read bootstrap config, err: %w", err)
	}

	log.Debug("bootstrap config: %#v", config)
	cmdFile, err := exec.LookPath(config.Command)
	if err != nil {
		log.Error("failed get cmd file, err: %v", err)
		return fmt.Errorf("failed get cmd file, err: %w", err)
	}
	if config.Namespaces.CloneNewUTC {
		if config.OS.Hostname != "" {
			if err := unix.Sethostname([]byte(config.OS.Hostname)); err != nil {
				log.Error("failed set hostname, err: %v", err)
				return fmt.Errorf("failed set hostname, err: %w", err)
			}
		}
		if config.OS.Domainname != "" {
			if err := unix.Setdomainname([]byte(config.OS.Domainname)); err != nil {
				log.Error("failed set domainname, err: %v", err)
				return fmt.Errorf("failed set domainname, err: %w", err)
			}
		}
	}
	if config.WorkDir != "" {
		if err := os.Chdir(config.WorkDir); err != nil {
			log.Error("failed chdir, err: %v", err)
			return fmt.Errorf("failed chdir, err: %w", err)
		}
	}

	err = unix.Exec(cmdFile, append([]string{config.Command}, config.Args...), os.Environ())
	log.Debug("command finished")
	return err
}
