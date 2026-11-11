package flags

import (
	"os"
	"testing"
	"time"
)

func TestGetEnvironmentVariableOrFlag(t *testing.T) {
	t.Run("unset preserves flag", func(t *testing.T) {
		t.Setenv("CRAWLER_TEST_MISSING", "")
		if err := os.Unsetenv("CRAWLER_TEST_MISSING"); err != nil {
			t.Fatal(err)
		}
		value := "original"
		if err := getEnvironmentVariableOrFlag("CRAWLER_TEST_MISSING", &value); err != nil || value != "original" {
			t.Fatalf("got %q, %v", value, err)
		}
	})
	t.Run("valid values", func(t *testing.T) {
		var unsigned uint
		var unsigned64 uint64
		var integer int
		var integer64 int64
		var decimal float64
		var boolean bool
		var duration time.Duration
		var text string
		for _, tc := range []struct {
			env   string
			value any
		}{
			{"42", &unsigned}, {"18446744073709551615", &unsigned64},
			{"-42", &integer}, {"-1234567890123", &integer64},
			{"1.5", &decimal}, {"true", &boolean}, {"2h30m", &duration}, {"", &text},
		} {
			t.Setenv("CRAWLER_TEST_VALUE", tc.env)
			if err := getEnvironmentVariableOrFlag("CRAWLER_TEST_VALUE", tc.value); err != nil {
				t.Fatalf("parsing %q: %v", tc.env, err)
			}
		}
		if unsigned != 42 || unsigned64 != ^uint64(0) || integer != -42 || integer64 != -1234567890123 || decimal != 1.5 || !boolean || duration != 150*time.Minute || text != "" {
			t.Fatalf("unexpected parsed values: %d %d %d %d %g %t %v %q", unsigned, unsigned64, integer, integer64, decimal, boolean, duration, text)
		}
	})
	t.Run("invalid values", func(t *testing.T) {
		for _, tc := range []struct {
			env   string
			value any
		}{
			{"-1", new(uint)}, {"overflow", new(uint64)}, {"1.5", new(int)},
			{"bad", new(int64)}, {"bad", new(float64)}, {"maybe", new(bool)}, {"2days", new(time.Duration)},
		} {
			t.Setenv("CRAWLER_TEST_VALUE", tc.env)
			if err := getEnvironmentVariableOrFlag("CRAWLER_TEST_VALUE", tc.value); err == nil {
				t.Errorf("expected error parsing %q into %T", tc.env, tc.value)
			}
		}
	})
}
