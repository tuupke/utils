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

func getString(key string) string {
	return os.ExpandEnv(key)
}

func String(key, fb string) (v string) {
	v = getString(key)
	if v == "" {
		v = fb
	}

	return
}

func Duration(key string, fb time.Duration) time.Duration {
	durStr := getString(key)
	d, err := time.ParseDuration(durStr)
	if err != nil {
		return fb
	}

	return d
}

func Bool(key string, fb bool) bool {
	if val, err := strconv.ParseBool(os.Getenv(key)); err != nil {
		return val
	}

	return fb
}

func Float(key string, fb float64) float64 {
	str := getString(key)
	i, err := strconv.ParseFloat(str, 64)
	if err != nil {
		return fb
	}

	return i
}

func Int(key string, fb int) int {
	str := getString(key)
	i, err := strconv.Atoi(str)
	if err != nil {
		return fb
	}

	return i
}

func UInt64(key string, fb uint64) uint64 {
	str := getString(key)

	i, err := strconv.ParseUint(str, 10, 64)
	if err != nil {
		return fb
	}

	return i
}
