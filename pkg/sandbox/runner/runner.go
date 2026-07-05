package runner

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"litebox/pkg/log"
)

type Runner interface {
	RunUtil(context.Context) error
}

type runner struct {
	config *Config
}

func NewRunner(config Config) Runner {
	return &runner{
		config: &config,
	}
}

func (r *runner) RunUtil(ctx context.Context) error {
	if r.config.Timeout > 0 {
		var cancelFunc context.CancelFunc
		ctx, cancelFunc = context.WithTimeout(ctx, r.config.Timeout)
		defer cancelFunc()
	}
	return r.runBootstrap(ctx)
}

func (r *runner) bootstrap() (string, []string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", nil, err
	}

	args := []string{"bootstrap"}
	if r.config.Verbose {
		args = append(args, "-v")
	}
	return path, args, nil
}

func (r *runner) runBootstrap(ctx context.Context) error {
	name, args, err := r.bootstrap()
	if err != nil {
		return fmt.Errorf("failed found bootstrap file: %w", err)
	}
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = []string{}
	cmd.Dir = "/"
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.ExtraFiles = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid:    true,
		Pdeathsig:  syscall.SIGKILL,
		Cloneflags: r.cloneFlags(),
	}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed start command: %w", err)
	}
	log.Debug("start cmd pid: %d", cmd.Process.Pid)
	return cmd.Wait()
}

func (r *runner) cloneFlags() uintptr {
	var flags uintptr
	if r.config.CloneNewCgroup {
		flags |= syscall.CLONE_NEWCGROUP
	}
	if r.config.CloneNewIPC {
		flags |= syscall.CLONE_NEWIPC
	}
	if r.config.CloneNewMnt {
		flags |= syscall.CLONE_NEWNS
	}
	if r.config.CloneNewNet {
		flags |= syscall.CLONE_NEWNET
	}
	if r.config.CloneNewPid {
		flags |= syscall.CLONE_NEWPID
	}
	if r.config.CloneNewTime {
		flags |= syscall.CLONE_NEWTIME
	}
	if r.config.CloneNewUser {
		flags |= syscall.CLONE_NEWUSER
	}
	if r.config.CloneNewUTC {
		flags |= syscall.CLONE_NEWUTS
	}
	return flags
}
