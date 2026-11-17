package testkit

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/benditandayusaputra/tepati/api/internal/assembly"
	klgstore "github.com/benditandayusaputra/tepati/api/internal/klg/adapter/store"
	klgusecase "github.com/benditandayusaputra/tepati/api/internal/klg/usecase"
	"github.com/benditandayusaputra/tepati/api/internal/platform/idgen"
	schedulestore "github.com/benditandayusaputra/tepati/api/internal/schedule/adapter/store"
	scheduleusecase "github.com/benditandayusaputra/tepati/api/internal/schedule/usecase"
)

const InPersonMaster = "master-konfirmasi-langsung-uji-32-karakter"

func NewOperations(t *testing.T, pool *pgxpool.Pool, clock *ManualClock) assembly.Operations {
	t.Helper()
	writer := NewSealWriter(t)
	calendar := &scheduleusecase.Service{Store: schedulestore.New(pool, writer), Clock: clock, IDs: idgen.UUIDv7{}}
	inPerson := &klgusecase.Service{Repository: klgstore.New(pool), Master: []byte(InPersonMaster), Clock: clock}
	ops, err := assembly.NewOperations(assembly.OperationsDeps{
		Pool: pool, InPerson: inPerson, Sealer: writer, Schedule: calendar, Clock: clock, IDs: idgen.UUIDv7{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return ops
}
