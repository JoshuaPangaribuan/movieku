package apperror_test

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

type TraceSuite struct {
	suite.Suite
}

func TestTraceSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(TraceSuite))
}

func (s *TraceSuite) lineOf(err error) int {
	origin, ok := apperror.Origin(err)
	s.Require().True(ok)
	frame, _ := runtime.CallersFrames([]uintptr{origin}).Next()
	return frame.Line
}

func (s *TraceSuite) TestFirstTraceWinsThroughWrapping() {
	_, _, line, _ := runtime.Caller(0)
	first := apperror.Trace(errDatabase)

	again := apperror.Trace(fmt.Errorf("list movies: %w", first))

	s.Equal(line+1, s.lineOf(again))
	s.ErrorIs(again, errDatabase)
	s.EqualError(again, "list movies: database exploded")
}

func (s *TraceSuite) TestNilStaysNil() {
	s.NoError(apperror.Trace(nil))
}

func (s *TraceSuite) TestUntracedErrorHasNoOrigin() {
	_, ok := apperror.Origin(errDatabase)
	s.False(ok)
}
