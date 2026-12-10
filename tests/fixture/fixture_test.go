package fixture

import (
	"flag"
	"os"
	"testing"
	"time"
)

func TestSum(t *testing.T) {
	t.Parallel()

	if got := Sum(2, 3); got != 5 {
		t.Errorf("Sum(2, 3) = %d, want 5", got)
	}
}

// TestGoTestTimeout holds the Go workflow's test step to the time limit it names. The step
// passes its go-test-timeout input to go test as -timeout and leaves the same value in
// GO_TEST_TIMEOUT, so under the workflow this test's binary runs with exactly that limit.
// On GitHub nothing but that step runs this package's tests, so a missing variable there is
// a failure; anywhere else there is nothing to compare, and the test is skipped.
func TestGoTestTimeout(t *testing.T) {
	t.Parallel()

	named := os.Getenv("GO_TEST_TIMEOUT")
	if named == "" {
		if os.Getenv("GITHUB_ACTIONS") != "true" {
			t.Skip("GO_TEST_TIMEOUT is not set: the Go workflow is not running this test")
		}
		t.Fatal("GO_TEST_TIMEOUT is not set: the Go workflow's test step must name the time limit it gives go test")
	}
	want, err := time.ParseDuration(named)
	if err != nil {
		t.Fatalf("GO_TEST_TIMEOUT = %q is not a Go duration: %v", named, err)
	}

	f := flag.Lookup("test.timeout")
	if f == nil {
		t.Fatal("the test binary has no test.timeout flag")
	}
	getter, ok := f.Value.(flag.Getter)
	if !ok {
		t.Fatalf("the test binary's test.timeout flag holds %q and cannot give it as a duration", f.Value.String())
	}
	got, ok := getter.Get().(time.Duration)
	if !ok {
		t.Fatalf("the test binary's test.timeout flag holds %q, not a duration", f.Value.String())
	}

	t.Logf("go test allows this package's tests %s", got)
	if got != want {
		t.Errorf("go test allows this package's tests %s, and the workflow's step names %s (GO_TEST_TIMEOUT): the step must pass -timeout \"$GO_TEST_TIMEOUT\" to go test", got, want)
	}
}
