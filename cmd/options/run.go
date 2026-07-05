package options

import (
	"time"

	"litebox/pkg/sandbox/runner"

	"github.com/spf13/pflag"
)

type RunOption struct {
	Command string
	Timeout time.Duration

	WorkDir string

	DisableCloneNewAll    bool
	DisableCloneNewCgroup bool
	DisableCloneNewIPC    bool
	DisableCloneNewMnt    bool
	DisableCloneNewNet    bool
	DisableCloneNewPid    bool
	DisableCloneNewTime   bool
	DisableCloneNewUser   bool
	DisableCloneNewUTC    bool

	Verbose bool
}

func NewRunOption() *RunOption {
	return &RunOption{}
}

func (o *RunOption) AddFlags(flagSet *pflag.FlagSet) {
	fs := pflag.NewFlagSet("run", pflag.ExitOnError)
	fs.StringVarP(&o.Command, "cmd", "c", "/bin/id", "command")
	fs.DurationVarP(&o.Timeout, "timeout", "t", 5*time.Minute, "command timeout(0: no time limit )")
	fs.StringVarP(&o.WorkDir, "workdir", "w", "/", "work directory")
	fs.BoolVarP(&o.DisableCloneNewAll, "disable_clone_newall", "", false, "disable clone new all namespace")
	fs.BoolVarP(&o.DisableCloneNewCgroup, "disable_clone_newcgroup", "", false, "disable clone new cgroup namespace")
	fs.BoolVarP(&o.DisableCloneNewIPC, "disable_clone_newipc", "", false, "disable clone new ipc namespace")
	fs.BoolVarP(&o.DisableCloneNewMnt, "disable_clone_newmnt", "", false, "disable clone new mnt namespace")
	fs.BoolVarP(&o.DisableCloneNewNet, "disable_clone_newnet", "", false, "disable clone new net namespace")
	fs.BoolVarP(&o.DisableCloneNewPid, "disable_clone_newpid", "", false, "disable clone new pid namespace")
	fs.BoolVarP(&o.DisableCloneNewTime, "disable_clone_newtime", "", false, "disable clone new time namespace")
	fs.BoolVarP(&o.DisableCloneNewUser, "disable_clone_newuser", "", false, "disable clone new user namespace")
	fs.BoolVarP(&o.DisableCloneNewUTC, "disable_clone_newutc", "", false, "disable clone new utc namespace")

	fs.BoolVarP(&o.Verbose, "verbose", "v", false, "verbose")
	flagSet.AddFlagSet(fs)
}

func (o *RunOption) Validate() []error {
	return nil
}

func (o *RunOption) ToConfig(args []string) runner.Config {
	return runner.Config{
		Command: o.Command,
		Args:    args,
		Timeout: o.Timeout,
		WorkDir: o.WorkDir,

		CloneNewCgroup: !o.DisableCloneNewAll && !o.DisableCloneNewCgroup,
		CloneNewIPC:    !o.DisableCloneNewAll && !o.DisableCloneNewIPC,
		CloneNewMnt:    !o.DisableCloneNewAll && !o.DisableCloneNewMnt,
		CloneNewNet:    !o.DisableCloneNewAll && !o.DisableCloneNewMnt,
		CloneNewPid:    !o.DisableCloneNewAll && !o.DisableCloneNewPid,
		CloneNewTime:   !o.DisableCloneNewAll && !o.DisableCloneNewTime,
		CloneNewUser:   !o.DisableCloneNewAll && !o.DisableCloneNewUser,
		CloneNewUTC:    !o.DisableCloneNewAll && !o.DisableCloneNewUTC,

		Verbose: o.Verbose,
	}
}
