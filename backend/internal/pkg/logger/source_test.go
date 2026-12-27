package logger

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

type SourceSuite struct {
	suite.Suite
}

func TestSourceSuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(SourceSuite))
}

func (s *SourceSuite) TestShortPath() {
	type testCase struct {
		file string
		want string
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"repository":    {"C:/code/movieku/internal/modules/movies/repository/movies.go", "repository/movies.go"},
		"interactor":    {"C:/code/movieku/internal/modules/movies/interactor/query/list_movies.go", "interactor/query/list_movies.go"},
		"trimmed build": {"github.com/me/movieku/internal/modules/movies/repository/genres.go", "repository/genres.go"},
		"package":       {"/src/internal/pkg/httpserver/bind.go", "httpserver/bind.go"},
		"app":           {"/src/internal/app/app.go", "app/app.go"},
		"main":          {"/src/main.go", "main.go"},
	}, func(t *testing.T, test testCase) {
		assert.Equal(t, test.want, shortPath(test.file))
	})
}

func (s *SourceSuite) TestMissingOrigin() {
	s.Equal("unknown", sourceOf(0))
}
