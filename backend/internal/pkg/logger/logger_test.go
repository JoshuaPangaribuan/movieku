package logger_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/logger"
)

type LoggerSuite struct {
	suite.Suite
	output   bytes.Buffer
	previous *slog.Logger
}

func TestLoggerSuite(t *testing.T) {
	suite.Run(t, new(LoggerSuite))
}

func (s *LoggerSuite) SetupTest() {
	s.output.Reset()
	s.previous = slog.Default()
	slog.SetDefault(logger.New(&s.output))
}

func (s *LoggerSuite) TearDownTest() { slog.SetDefault(s.previous) }

func (s *LoggerSuite) TestLineHasFixedOrderAndRFC3339Time() {
	at := time.Date(2026, 12, 26, 6, 25, 54, 123456789, time.FixedZone("WIB", 7*60*60))
	record := slog.NewRecord(at, slog.LevelWarn, "first\nsecond", 0)
	record.AddAttrs(slog.Int("status", 400))

	s.Require().NoError(slog.Default().Handler().Handle(context.Background(), record))

	s.Equal(`{"level":"WARN","source":"unknown","time":"2026-12-26T06:25:54+07:00","message":"first\nsecond","status":400}`+"\n", s.output.String())
}

func (s *LoggerSuite) TestScopedAttributesFollowTheStandardOnes() {
	record := slog.NewRecord(time.Unix(0, 0).UTC(), slog.LevelInfo, "saved", 0)
	record.AddAttrs(slog.Int("id", 7))
	scoped := slog.Default().With("job", "import").WithGroup("movie")

	s.Require().NoError(scoped.Handler().Handle(context.Background(), record))

	s.Equal(`{"level":"INFO","source":"unknown","time":"1970-01-01T00:00:00Z","message":"saved","job":"import","movie":{"id":7}}`+"\n", s.output.String())
}

func (s *LoggerSuite) TestErrorPointsToWhereItWasTraced() {
	_, _, line, _ := runtime.Caller(0)
	err := apperror.Trace(errors.New("connection lost"))

	logger.LogError(context.Background(), slog.LevelError, fmt.Errorf("list movies: %w", err))

	s.Contains(s.output.String(), fmt.Sprintf(`"source":"logger/logger_test.go:%d"`, line+1))
	s.Contains(s.output.String(), `"message":"list movies: connection lost"`)
}

func (s *LoggerSuite) TestUntracedErrorPointsToTheLogCall() {
	_, _, line, _ := runtime.Caller(0)
	logger.LogError(context.Background(), slog.LevelError, errors.New("connection lost"))

	s.Contains(s.output.String(), fmt.Sprintf(`"source":"logger/logger_test.go:%d"`, line+1))
}

func (s *LoggerSuite) TestDebugIsHidden() {
	slog.Debug("probe")
	logger.LogError(context.Background(), slog.LevelDebug, errors.New("probe"))

	s.Empty(s.output.String())
}
