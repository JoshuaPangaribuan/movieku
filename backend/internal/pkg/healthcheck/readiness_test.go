package healthcheck_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/healthcheck"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

type ReadinessSuite struct {
	suite.Suite
}

func TestReadinessSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(ReadinessSuite))
}

func healthy(context.Context) error { return nil }

func failing(context.Context) error { return errors.New("connection refused") }

func (s *ReadinessSuite) TestReadyOnlyWhenEveryCheckPasses() {
	type testCase struct {
		checks map[string]healthcheck.Check
		want   healthcheck.Report
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"no checks": {
			checks: nil,
			want:   healthcheck.Report{Ready: true, Checks: map[string]bool{}},
		},
		"all healthy": {
			checks: map[string]healthcheck.Check{"database": healthy, "redis": healthy},
			want:   healthcheck.Report{Ready: true, Checks: map[string]bool{"database": true, "redis": true}},
		},
		"one failing": {
			checks: map[string]healthcheck.Check{"database": healthy, "redis": failing},
			want:   healthcheck.Report{Ready: false, Checks: map[string]bool{"database": true, "redis": false}},
		},
	}, func(t *testing.T, test testCase) {
		got := healthcheck.New(time.Second, test.checks).Readiness(t.Context())

		assert.Equal(t, test.want, got)
	})
}

func (s *ReadinessSuite) TestStuckCheckFailsAtTheTimeout() {
	synctest.Test(s.T(), func(t *testing.T) {
		release := make(chan struct{})
		defer close(release)
		ignoresContext := func(context.Context) error {
			<-release
			return nil
		}
		health := healthcheck.New(time.Second, map[string]healthcheck.Check{"database": healthy, "kafka": ignoresContext})
		start := time.Now()

		got := health.Readiness(t.Context())

		assert.Equal(t, time.Second, time.Since(start))
		assert.Equal(t, healthcheck.Report{Ready: false, Checks: map[string]bool{"database": true, "kafka": false}}, got)
	})
}

func (s *ReadinessSuite) TestDrainingIsNotReady() {
	health := healthcheck.New(time.Second, map[string]healthcheck.Check{"database": healthy})

	health.StartDraining()

	s.False(health.Readiness(s.T().Context()).Ready)
}
