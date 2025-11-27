package env

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

func init() {
	_ = godotenv.Load()
}

func getString(key string) (v string, exists bool) {
	v, exists = os.LookupEnv(key)
	if !exists {
		return
	}

	v = os.Expand(v, os.Getenv)
	return
}

func String(key, fb string) (v string) {
	var ok bool
	v, ok = getString(key)
	if !ok {
		v = fb
	}

	return
}

func Duration(key string, fb time.Duration) time.Duration {
	durStr, ok := getString(key)
	if !ok {
		return fb
	}

	d, err := time.ParseDuration(durStr)
	if err != nil {
		return fb
	}

	return d
}

func Bool(key string, fb bool) bool {
	boolStr, ok := getString(key)
	if !ok {
		return fb
	}

	val, err := strconv.ParseBool(boolStr)
	if err != nil {
		return fb
	}

	return val
}

func Float(key string, fb float64) float64 {
	floatStr, ok := getString(key)
	if !ok {
		return fb
	}

	flt, err := strconv.ParseFloat(floatStr, 64)
	if err != nil {
		return fb
	}

	return flt
}

func Int(key string, fb int) int {
	intStr, ok := getString(key)
	if !ok {
		return fb
	}

	i, err := strconv.Atoi(intStr)
	if err != nil {
		return fb
	}

	return i
}

func UInt64(key string, fb uint64) uint64 {
	uintStr, ok := getString(key)
	if !ok {
		return fb
	}

	i, err := strconv.ParseUint(uintStr, 10, 64)
	if err != nil {
		return fb
	}

	return i
}
