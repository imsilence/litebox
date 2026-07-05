package bootstrap

type Config struct {
	Verbose bool
}

func (c Config) Complete() (Bootstrap, error) {
	return NewBootstrap(c), nil
}
