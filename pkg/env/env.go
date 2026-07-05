package env

import (
	"errors"
	"os"
	"strconv"
)

func String(name string) string {
	return os.Getenv(name)
}

func StingOr(name string, value string) string {
	if env, ok := os.LookupEnv(name); ok && env != "" {
		return env
	}
	return value
}

func Int(name string) (int, error) {
	if env, ok := os.LookupEnv(name); ok && env != "" {
		return strconv.Atoi(env)
	}
	return 0, errors.New("not found")
}

func IntOr(name string, value int) int {
	if env, ok := os.LookupEnv(name); ok && env != "" {
		if v, err := strconv.Atoi(env); err == nil {
			return v
		}
	}
	return value
}

func BoolOr(name string, value bool) bool {
	if env, ok := os.LookupEnv(name); ok && env != "" {
		if v, err := strconv.ParseBool(env); err == nil {
			return v
		}
	}
	return value
}

func Bool(name string) (bool, error) {
	if env, ok := os.LookupEnv(name); ok && env != "" {
		return strconv.ParseBool(env)
	}
	return false, errors.New("not found")
}
