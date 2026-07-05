package runner

import "time"

type Config struct {
	Command string
	Args    []string
	Timeout time.Duration

	WorkDir string

	CloneNewCgroup bool
	CloneNewIPC    bool
	CloneNewMnt    bool
	CloneNewNet    bool
	CloneNewPid    bool
	CloneNewTime   bool
	CloneNewUser   bool
	CloneNewUTC    bool

	Verbose bool
}

func (c Config) Complete() (Runner, error) {
	return NewRunner(c), nil
}
