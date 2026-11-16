package numbering

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/platform/numbering/numberingdb"
)

var GlobalScope = uuid.Nil

type Request struct {
	ScopeID uuid.UUID
	Prefix  string
	At      time.Time
	Zone    *time.Location
	Digits  int
}

func Next(ctx context.Context, db numberingdb.DBTX, request Request) (string, error) {
	period := request.At.In(request.Zone).Format("200601")
	value, err := numberingdb.New(db).NextSequence(ctx, numberingdb.NextSequenceParams{
		ScopeID: request.ScopeID, Prefix: request.Prefix, Period: period,
	})
	if err != nil {
		return "", fmt.Errorf("next %s number: %w", request.Prefix, err)
	}
	return Format(request.Prefix, period, int(value), request.Digits), nil
}

func Format(prefix, period string, value, digits int) string {
	return fmt.Sprintf("%s-%s-%0*d", prefix, period, digits, value)
}
