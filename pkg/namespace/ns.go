package namespace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"litebox/pkg/file"
)

var (
	names = strings.Split("cgroup,ipc,mnt,net,pid,pid_for_children,time,time_for_children,user,uts", ",")
)

func NS(pid int) (Namespace, error) {
	return ns(fmt.Sprintf("/proc/%d/ns", pid))
}

func SelfNS() (Namespace, error) {
	return ns("/proc/self/ns")
}

func ns(dir string) (Namespace, error) {
	if ok, err := file.Exist(dir); err != nil {
		return Namespace{}, err
	} else if !ok {
		return Namespace{}, errors.New("namespace not found")
	}

	kvs := make(map[string]string)
	for _, name := range names {
		value, err := readNS(filepath.Join(dir, name))
		if err != nil {
			return Namespace{}, err
		}
		kvs[name] = value
	}
	return Namespace{
		Cgroup:          kvs["cgroup"],
		IPC:             kvs["ipc"],
		Mnt:             kvs["mnt"],
		Net:             kvs["net"],
		Pid:             kvs["pid"],
		PidForChildren:  kvs["pid_for_children"],
		Time:            kvs["time"],
		TimeForChildren: kvs["time_for_children"],
		User:            kvs["user"],
		UTS:             kvs["uts"],
	}, nil
}

func readNS(path string) (string, error) {
	link, err := os.Readlink(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	pos := strings.LastIndex(link, "[")
	if pos == -1 {
		return "", nil
	}
	return link[pos+1 : len(link)-1], nil

}
