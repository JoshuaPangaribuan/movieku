package testcase

import "testing"

func RunParallel[Case any](t *testing.T, cases map[string]Case, check func(t *testing.T, test Case)) {
	t.Helper()
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			check(t, test)
		})
	}
}
