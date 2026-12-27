package apperror_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

var errDatabase = errors.New("database exploded")

func TestFromFindsClassifiedErrorThroughWrapping(t *testing.T) {
	notFound := apperror.NotFound("MOVIE_NOT_FOUND", "movie not found").WithCause(errDatabase)
	wrapped := fmt.Errorf("book movie: %w", notFound)

	if got := apperror.From(wrapped); got != notFound {
		t.Errorf("From() = %v, want %v", got, notFound)
	}
	if !errors.Is(wrapped, errDatabase) {
		t.Error("the cause is not reachable through errors.Is")
	}
}

func TestFromPrefersOutermostClassification(t *testing.T) {
	upstream := apperror.NotFound("PAYMENT_NOT_FOUND", "payment not found")
	reclassified := apperror.Internal("PAYMENT_LOST", "payment failed").WithCause(upstream)

	if got := apperror.From(reclassified); got.Kind != apperror.KindInternal {
		t.Errorf("Kind = %v, want KindInternal", got.Kind)
	}
}

func TestFromHidesUnclassifiedErrorFromMessage(t *testing.T) {
	got := apperror.From(errDatabase)

	if got.Kind != apperror.KindInternal {
		t.Errorf("Kind = %v, want KindInternal", got.Kind)
	}
	if strings.Contains(got.Message, errDatabase.Error()) {
		t.Errorf("Message = %q leaks the cause", got.Message)
	}
	if !strings.Contains(got.Error(), errDatabase.Error()) {
		t.Errorf("Error() = %q, want it to include the cause for logs", got.Error())
	}
}

func TestWithCauseDoesNotChangeSharedError(t *testing.T) {
	shared := apperror.Conflict("SEAT_TAKEN", "seat is taken")
	_ = shared.WithCause(errDatabase)

	if errors.Unwrap(shared) != nil {
		t.Error("WithCause modified the original error")
	}
}
