package runner

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"github.com/containerd/cgroups/v3/cgroup2"
	"golang.org/x/sys/unix"

	"litebox/pkg/constants"
	"litebox/pkg/env"
	"litebox/pkg/io"
	"litebox/pkg/log"
	"litebox/pkg/process"
	"litebox/pkg/sandbox/bootstrap"
)

const (
	stdioFdOffset = 3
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

func (r *runner) createCgroupManager(pid int) (*cgroup2.Manager, error) {
	resources := r.config.Cgroups.ToResources()
	return cgroup2.NewSystemd("/", fmt.Sprintf("litebox.%d.slice", pid), -1, resources)
}

func (r *runner) runBootstrap(ctx context.Context) (rtErr error) {
	name, args, err := r.bootstrap()
	if err != nil {
		log.Error("failed get bootstrap command, err: %v", err)
		return fmt.Errorf("failed get bootstrap command, err: %w", err)
	}
	socketPair, err := process.NewSocketPair("init")
	if err != nil {
		log.Error("failed get init socket pair, err: %v", err)
		return fmt.Errorf("failed get init socket pair, err: %w", err)
	}
	defer func() {
		_ = socketPair.Close()
	}()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", constants.GoMaxProcs, env.String(constants.GoMaxProcs)))
	cmd.Dir = "/"
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.ExtraFiles = []*os.File{}
	cmd.ExtraFiles = append(cmd.ExtraFiles, socketPair.Right)
	cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%d", constants.InitSocketPairFD, stdioFdOffset+len(cmd.ExtraFiles)-1))
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid:     true,
		Pdeathsig:   syscall.SIGKILL,
		Cloneflags:  r.config.Namespaces.ToCloneFlags(),
		AmbientCaps: []uintptr{unix.CAP_SYS_ADMIN, unix.CAP_SYS_RESOURCE, unix.CAP_SYS_NICE},
	}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed start boostrap command: %w", err)
	}

	if cmd.Process == nil {
		return fmt.Errorf("failed start command, process is nil")
	}

	defer func() {
		if rtErr != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()

	_ = socketPair.CloseRight()
	log.Debug("bootstrap command started, pid: %d", cmd.Process.Pid)
	if r.config.Cgroups.Enable {
		manager, err := r.createCgroupManager(cmd.Process.Pid)
		if err != nil {
			rtErr = fmt.Errorf("failed create cgroup manager, err: %w", err)
			return
		}
		defer func() {
			_ = manager.DeleteSystemd()
		}()

		if err := manager.AddProc(uint64(cmd.Process.Pid)); err != nil {
			rtErr = fmt.Errorf("failed add bootstrap command to cgroup, err: %w", err)
			return
		}
		log.Debug("completed boostrap command cgroup config, pid: %d", cmd.Process.Pid)
	}
	if err := io.WriteJson(socketPair.Left, r.buildBootstrapConfig()); err != nil {
		rtErr = fmt.Errorf("failed write bootstrap config, err: %w", err)
		return
	}

	err = cmd.Wait()
	log.Debug("bootstrap command finished, pid: %d, code: %d, stime: %#v, utime: %#v, usage: %#v", cmd.ProcessState.Pid(), cmd.ProcessState.ExitCode(), cmd.ProcessState.SystemTime(), cmd.ProcessState.UserTime(), cmd.ProcessState.SysUsage())
	return err
}

func (r *runner) buildBootstrapConfig() bootstrap.Config {
	return bootstrap.Config{
		Command: r.config.Command,
		Args:    r.config.Args,

		Rootfs:  r.config.Rootfs,
		WorkDir: r.config.WorkDir,

		Namespaces:     r.config.Namespaces,
		OS:             r.config.OS,
		Rlimit:         r.config.Rlimit,
		SeccompPolicy:  r.config.SeccompPolicy,
		LandLockPolicy: r.config.LandLockPolicy,

		Mounts: r.config.Mounts,

		Verbose: r.config.Verbose,
	}
}
