package env_test

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tuupke/utils/env"
)

type TestCase[T any] struct {
	key      string
	value    string
	fallback T
	expected T
}

func FuzzTestString(f *testing.F) {
	f.Fuzz(func(t *testing.T, s string) {
		// Skip if the string contains a variable expansion or a null byte
		if strings.Contains(s, "$") || strings.Contains(s, "\x00") {
			return
		}

		testWithType(t, env.String, []TestCase[string]{
			{key: "FUZZ_KEY", value: s, fallback: s + "bar", expected: s},
		})
	})
}

func TestString(t *testing.T) {
	testWithType(t, env.String, []TestCase[string]{
		{key: "EMPTY_STRING", value: "", fallback: "bar", expected: ""},
		{key: "NONEMPTY_STRING", value: "foo", fallback: "foobar", expected: "foo"},
		{key: "TEST_EXPANSION", value: "${NONEMPTY_STRING}bar", fallback: "fooz", expected: "foobar"},
		{key: "TEST_EXPANSION_ALT", value: "$NONEMPTY_STRING bar", fallback: "fooz", expected: "foo bar"},
	})
}

func FuzzTestDuration(f *testing.F) {
	f.Skip()
	f.Fuzz(func(t *testing.T, d int64) {
		dur := time.Duration(d)
		testWithType(t, env.Duration, []TestCase[time.Duration]{
			{key: "FUZZ_KEY", value: dur.String(), fallback: dur - time.Second, expected: dur},
		})
	})
}

func TestDuration(t *testing.T) {
	t.Skip()
	fallback := 1337 * time.Second

	// Construct basic tests
	tests := []TestCase[time.Duration]{
		{key: "EMPTY_STRING", value: "", fallback: fallback, expected: fallback},
		{key: "NONEMPTY_STRING", value: "foo", fallback: fallback, expected: fallback},
		{key: "EMPTY_VALUE", value: "0", fallback: fallback, expected: 0},
		{key: "NEGATIVE_VALUE", value: "-15", fallback: fallback, expected: -15},
		{key: "TEST_EXPANSION", value: "${NEGATIVE_VALUE}1", fallback: fallback, expected: -151},
		{key: "TEST_EXPANSION_ALT", value: "1$EMPTY_VALUE", fallback: fallback, expected: 10},
		{key: "TEST_INVALID_EXPANSION", value: "$EMPTY_VALUE 1", fallback: fallback, expected: fallback},
	}

	durations := []time.Duration{time.Nanosecond, time.Microsecond, time.Millisecond, time.Second, time.Minute, time.Hour}
	units := []string{"ns", "us", "ms", "s", "m", "h"}
	for i, duration := range durations {
		unit := units[i]

		tests = append(tests,
			TestCase[time.Duration]{key: "KEY_" + strings.ToUpper(unit), value: "1" + unit, fallback: 0, expected: duration},
			TestCase[time.Duration]{key: "KEY_" + strings.ToUpper(unit), value: "-1" + unit, fallback: 0, expected: -duration},
			TestCase[time.Duration]{key: "KEY_" + strings.ToUpper(unit), value: "15" + unit, fallback: 0, expected: 15 * duration},
			TestCase[time.Duration]{key: "KEY_" + strings.ToUpper(unit), value: "-15" + unit, fallback: 0, expected: -15 * duration},
		)
	}

	testWithType(t, env.Duration, tests)
}

func TestBool(t *testing.T) {
	testWithType(t, env.Bool, []TestCase[bool]{
		{key: "EMPTY_STRING", value: "", fallback: true, expected: true},         // Invalid value, fallback
		{key: "NONEMPTY_STRING", value: "foo", fallback: true, expected: true},   // Invalid value, fallback
		{key: "FALSY_INT_VALUE", value: "0", fallback: true, expected: false},    // Falsy
		{key: "TRUTHY_VALUE", value: "1", fallback: false, expected: true},       // Truthy
		{key: "NEGATIVE_VALUE", value: "-15", fallback: true, expected: true},    // Invalid, fallback
		{key: "INVALID_TRUTHY", value: "2", fallback: true, expected: true},      // Invalid, fallback
		{key: "INVALID_TRUTHY_ALT", value: "11", fallback: true, expected: true}, // Invalid, fallback
		{key: "TRUE_VALUE", value: "true", fallback: false, expected: true},      // True
		{key: "FALSE_VALUE", value: "false", fallback: true, expected: false},    // False

		{key: "TEST_EXPANSION", value: "${TRUTHY_VALUE}", fallback: false, expected: true},       // Truthy
		{key: "TEST_EXPANSION_ALT", value: "$TRUE_VALUE", fallback: false, expected: true},       // True
		{key: "TEST_INVALID_EXPANSION", value: "$EMPTY_VALUE 1", fallback: true, expected: true}, // Invalid value, fallback
	})
}

// For now only 'f' is supported.
var floatFormats = []byte{
	//'b',
	//'e',
	//'E',
	'f',
	//'g',
	//'G',
	//'x',
	//'X',
}

func TestRoundFloat(t *testing.T) {
	t.Skip()
	tests := []struct {
		pre, post float64
		precision int
	}{
		{1.575, 1.57, 2},
		{1.576, 1.58, 2},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("%v_%v", test.pre, test.precision), func(t *testing.T) {
			assert.Equal(t, roundFloat(test.pre, test.precision), test.post)
		})
	}
}

func roundFloat(val float64, precision int) float64 {
	if precision < 0 {
		return val
	}

	ratio := math.Pow(10, float64(precision))
	if val < 0 {
		return math.Ceil(val*ratio) / ratio
	} else {
		return math.Floor(val*ratio) / ratio
	}

	return math.RoundToEven(val*ratio) / ratio
}

func FuzzTestFloat(f *testing.F) {
	f.Skip()
	f.Fuzz(func(t *testing.T, d float64, f uint8, p int8) {
		format := floatFormats[int(f)%len(floatFormats)]

		// Clamp precision to [-1, 10]
		prec := int(math.Max(-1, math.Min(10, float64(p))))

		expected := roundFloat(d, prec)

		val := strconv.FormatFloat(d, format, prec, 64)
		t.Logf("string: '%v', expected: %v, original: '%v', precision: %v\n", val, expected, d, prec)
		testWithType(t, env.Float, []TestCase[float64]{
			{key: "FUZZ_KEY", value: val, fallback: d - 1, expected: expected},
		})
	})
}

func TestFloat(t *testing.T) {
	testWithType(t, env.Float, []TestCase[float64]{
		{key: "EMPTY_STRING", value: "", fallback: 1337, expected: 1337},
		{key: "NONEMPTY_STRING", value: "foo", fallback: 1337, expected: 1337},
		{key: "EMPTY_VALUE", value: "0", fallback: 1337, expected: 0},
		{key: "NEGATIVE_VALUE", value: "-15", fallback: 1337, expected: -15},
		{key: "NEGATIVE_VALUE1", value: "-65.0000000000", fallback: 1337, expected: -65},

		{key: "TEST_EXPANSION", value: "${NEGATIVE_VALUE}1", fallback: 1337, expected: -151},
		{key: "TEST_EXPANSION_ALT", value: "1$EMPTY_VALUE", fallback: 1337, expected: 10},
		{key: "TEST_INVALID_EXPANSION", value: "$EMPTY_VALUE 1", fallback: 1337, expected: 1337},
	})
}

func TestFloatExhaustive(t *testing.T) {
	t.Skip()
	values := []float64{
		0,
		-0,
		-65,
		-1.125,
		1.575,
		-0.23,
		1.125,
		1.0,
		1.01,
		-12.000005,
		1337.00001,
	}

	var tests = make([]TestCase[float64], 0, 150)

	for _, format := range floatFormats {
		for _, test := range values {
			for precision := range 12 {
				precision--
				val := strconv.FormatFloat(test, format, precision, 64)
				expected := roundFloat(test, precision)

				key := fmt.Sprintf("RUN%v_%v::%v::%v::%v", len(tests), val, expected, val, precision)

				tests = append(tests, TestCase[float64]{
					key: key, value: val, fallback: test * -1, expected: expected,
				})
			}
		}
	}

	testWithType(t, env.Float, tests)
}

func FuzzTestInt(f *testing.F) {
	f.Fuzz(func(t *testing.T, d int) {
		testWithType(t, env.Int, []TestCase[int]{
			{key: "FUZZ_KEY", value: strconv.Itoa(d), fallback: d - 1, expected: d},
		})
	})
}

func TestInt(t *testing.T) {
	testWithType(t, env.Int, []TestCase[int]{
		{key: "EMPTY_STRING", value: "", fallback: 1337, expected: 1337},
		{key: "NONEMPTY_STRING", value: "foo", fallback: 1337, expected: 1337},
		{key: "EMPTY_VALUE", value: "0", fallback: 1337, expected: 0},
		{key: "NEGATIVE_VALUE", value: "-15", fallback: 1337, expected: -15},

		{key: "TEST_EXPANSION", value: "${NEGATIVE_VALUE}1", fallback: 1337, expected: -151},
		{key: "TEST_EXPANSION_ALT", value: "1$EMPTY_VALUE", fallback: 1337, expected: 10},
		{key: "TEST_INVALID_EXPANSION", value: "$EMPTY_VALUE 1", fallback: 1337, expected: 1337},
	})
}

func testWithType[T any](t *testing.T, retFunc func(string, T) T, tests []TestCase[T]) {
	for _, test := range tests {
		t.Run(test.value+"_("+test.key+")", func(t *testing.T) {
			// Ensure the value is unset
			require.Nil(t, os.Unsetenv(test.key))

			// Test what happens if the value is unset, must always be the fallback
			assert.EqualValues(t, test.fallback, retFunc(test.key, test.fallback))

			// Set the value and test again
			err := os.Setenv(test.key, test.value)
			require.Nil(t, err)

			assert.EqualValues(t, test.expected, retFunc(test.key, test.fallback))
		})
	}
}
