package entity

import (
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/movies/domain"
)

func UUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

func dateOf(date domain.ReleaseDate) pgtype.Date {
	return pgtype.Date{Time: date.Time(), Valid: true}
}

func timestampOf(moment time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: moment, Valid: true}
}

func convertPointer[To, From ~string](value *From) *To {
	if value == nil {
		return nil
	}
	converted := To(*value)
	return &converted
}
