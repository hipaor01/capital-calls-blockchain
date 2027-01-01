package indexer

import (
	"context"
	"errors"
	"log/slog"
	"math/big"
	"slices"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/jackc/pgx/v5"

	"github.com/hipaor01/capital-calls-blockchain/backend/internal/domain"
	"github.com/hipaor01/capital-calls-blockchain/backend/internal/store"
	"github.com/hipaor01/capital-calls-blockchain/backend/internal/store/storetest"
)

var errRPC = errors.New("RPC down")

// fakeChain has one log of the fund in each block of logBlocks.
type fakeChain struct {
	head      uint64
	logBlocks []uint64
	fork      byte   // Changes every block hash.
	failAt    uint64 // ReadBatch fails if the range includes it.
	reads     [][2]uint64
}

func (c *fakeChain) block(number uint64) domain.Block {
	hash := common.BigToHash(new(big.Int).SetUint64(number))
	hash[0] = c.fork
	return domain.Block{Number: number, Hash: hash, Time: time.Unix(int64(number), 0)}
}

func (c *fakeChain) Finalized(context.Context) (domain.Block, error) { return c.block(c.head), nil }

func (c *fakeChain) Block(_ context.Context, number uint64) (domain.Block, error) {
	return c.block(number), nil
}

func (c *fakeChain) ReadBatch(_ context.Context, d domain.Deployment, first, last uint64) (domain.Batch, error) {
	if c.failAt >= first && c.failAt <= last {
		return domain.Batch{}, errRPC
	}
	c.reads = append(c.reads, [2]uint64{first, last})
	batch := domain.Batch{End: c.block(last)}
	for number := first; number <= last; number++ {
		hasLog := slices.Contains(c.logBlocks, number)
		if hasLog {
			batch.Logs = append(batch.Logs, types.Log{
				Address: d.Fund, BlockNumber: number, BlockHash: c.block(number).Hash, TxHash: common.HexToHash("0x1"),
			})
		}
		if hasLog || number == last {
			batch.Blocks = append(batch.Blocks, c.block(number))
		}
	}
	return batch, nil
}

type fixture struct {
	*Indexer
	t     *testing.T
	db    *pgx.Conn
	store *store.Store
}

func setUp(t *testing.T, chain *fakeChain) fixture {
	t.Helper()
	url := storetest.Database(t)
	s, err := store.Open(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	db, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(context.Background()) })

	d := domain.Deployment{ChainID: 1337, Fund: common.HexToAddress("0xf0"), StartBlock: 100}
	id, err := s.RegisterDeployment(t.Context(), d)
	if err != nil {
		t.Fatal(err)
	}
	return fixture{New(chain, s, slog.New(slog.DiscardHandler), id, d, 10), t, db, s}
}

// expect checks the cursor and the blocks of the saved logs.
func (f fixture) expect(cursor uint64, logBlocks ...uint64) {
	f.t.Helper()
	saved, err := f.store.Cursor(f.t.Context(), f.deploymentID)
	if err != nil {
		f.t.Fatal(err)
	}
	if saved == nil || saved.Number != cursor {
		f.t.Errorf("cursor: got %+v, want block %d", saved, cursor)
	}
	rows, err := f.db.Query(f.t.Context(), `
		SELECT b.number FROM raw_logs l JOIN blocks b ON b.deployment_id = l.deployment_id AND b.hash = l.block_hash
		ORDER BY l.id`)
	if err != nil {
		f.t.Fatal(err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[uint64])
	if err != nil {
		f.t.Fatal(err)
	}
	if !slices.Equal(got, logBlocks) {
		f.t.Errorf("logs: got blocks %v, want %v", got, logBlocks)
	}
}

func TestSyncBackfillsAndThenReadsOnlyNewBlocks(t *testing.T) {
	chain := &fakeChain{head: 125, logBlocks: []uint64{100, 109, 110, 125, 127}}
	f := setUp(t, chain)
	if err := f.Sync(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.expect(125, 100, 109, 110, 125)

	if err := f.Sync(t.Context()); err != nil {
		t.Fatal(err)
	}
	chain.head = 130
	if err := f.Sync(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.expect(130, 100, 109, 110, 125, 127)
	if want := [][2]uint64{{100, 109}, {110, 119}, {120, 125}, {126, 130}}; !slices.Equal(chain.reads, want) {
		t.Errorf("reads: got %v, want %v", chain.reads, want)
	}

	chain.head = 120 // A node that is behind.
	if err := f.Sync(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.expect(130, 100, 109, 110, 125, 127)
}

func TestSyncResumesAfterAFailure(t *testing.T) {
	chain := &fakeChain{head: 130, logBlocks: []uint64{100, 115, 130}, failAt: 115}
	f := setUp(t, chain)
	f.retry = maxRetry
	if err := f.Sync(t.Context()); !errors.Is(err, errRPC) {
		t.Fatalf("got %v", err)
	}
	if f.retry != minRetry {
		t.Errorf("the wait was not reset after saving a batch: %s", f.retry)
	}
	f.expect(109, 100)

	chain.failAt = 0
	if err := f.Sync(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.expect(130, 100, 115, 130)
}

func TestSaveBatchIsAllOrNothingAndRejectsReplays(t *testing.T) {
	chain := &fakeChain{head: 109, logBlocks: []uint64{100, 112}}
	f := setUp(t, chain)
	if err := f.Sync(t.Context()); err != nil {
		t.Fatal(err)
	}
	cursor := chain.block(109)
	batch, err := chain.ReadBatch(t.Context(), f.deployment, 110, 119)
	if err != nil {
		t.Fatal(err)
	}

	broken := batch
	broken.Logs = append(slices.Clone(batch.Logs), batch.Logs[0]) // Fails after the valid rows.
	if err := f.store.SaveBatch(t.Context(), f.deploymentID, &cursor, broken); err == nil {
		t.Fatal("a repeated log was accepted")
	}
	f.expect(109, 100)

	if err := f.store.SaveBatch(t.Context(), f.deploymentID, &cursor, batch); err != nil {
		t.Fatal(err)
	}
	for _, stale := range []*domain.Block{&cursor, nil} {
		if err := f.store.SaveBatch(t.Context(), f.deploymentID, stale, batch); !errors.Is(err, store.ErrCursorMoved) {
			t.Errorf("replay: got %v", err)
		}
	}
	f.expect(119, 100, 112)
}

func TestRunStopsIfASavedBlockChanges(t *testing.T) {
	chain := &fakeChain{head: 109, logBlocks: []uint64{100}}
	f := setUp(t, chain)
	if err := f.Sync(t.Context()); err != nil {
		t.Fatal(err)
	}
	chain.fork, chain.head = 1, 120
	if err := f.Run(t.Context()); !errors.Is(err, ErrChainChanged) {
		t.Errorf("got %v", err)
	}
	f.expect(109, 100)
}

func TestSyncRejectsAnRPCWithoutOldEvents(t *testing.T) {
	f := setUp(t, &fakeChain{head: 109})
	if err := f.Sync(t.Context()); err == nil {
		t.Fatal("a missing deployment event was accepted")
	}
	if cursor, err := f.store.Cursor(t.Context(), f.deploymentID); err != nil || cursor != nil {
		t.Errorf("got cursor %+v and error %v", cursor, err)
	}
}

func TestRunEndsCleanlyWhenCancelled(t *testing.T) {
	f := setUp(t, &fakeChain{head: 109, logBlocks: []uint64{100}})
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	if err := f.Run(ctx); err != nil {
		t.Errorf("got %v", err)
	}
	f.expect(109, 100)
}
