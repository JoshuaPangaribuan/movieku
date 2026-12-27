package query_test

import (
	"errors"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/interactor/query"
	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/mocks"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/testcase"
)

var (
	errStorage = errors.New("storage failed")
	drama      = domain.Genre{ID: uuid.New(), Slug: "drama", Name: "Drama"}
)

type GenreQuerySuite struct {
	suite.Suite
}

func TestGenreQuerySuite(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(GenreQuerySuite))
}

func (s *GenreQuerySuite) TestList() {
	type testCase struct {
		genres  []domain.Genre
		wantErr error
	}

	testcase.RunParallel(s.T(), map[string]testCase{
		"returns every genre":       {genres: []domain.Genre{drama}},
		"reports a storage failure": {wantErr: errStorage},
	}, func(t *testing.T, test testCase) {
		genres := mocks.NewGenreRepository(t)
		genres.EXPECT().List(mock.Anything).Return(test.genres, test.wantErr)

		got, err := query.NewGenreQuery(genres).List(t.Context())

		require.ErrorIs(t, err, test.wantErr)
		assert.Equal(t, test.genres, got)
	})
}
