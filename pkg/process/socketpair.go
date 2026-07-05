package process

import (
	"errors"
	"os"
	"sync"

	"golang.org/x/sys/unix"
)

type SocketPair struct {
	lock  sync.Mutex
	Left  *os.File
	Right *os.File
}

func NewSocketPair(name string) (*SocketPair, error) {
	pair, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	return &SocketPair{
		Left:  os.NewFile(uintptr(pair[1]), name+"-l"),
		Right: os.NewFile(uintptr(pair[0]), name+"-r"),
	}, nil
}

func (pair *SocketPair) Close() error {
	return errors.Join(pair.CloseLeft(), pair.CloseRight())
}

func (pair *SocketPair) CloseLeft() (err error) {
	if pair.Left != nil {
		err = pair.Left.Close()
		if err == nil {
			pair.Left = nil
		}
	}
	return
}
func (pair *SocketPair) CloseRight() (err error) {
	if pair.Right != nil {
		err = pair.Right.Close()
		if err == nil {
			pair.Right = nil
		}
	}
	return
}
