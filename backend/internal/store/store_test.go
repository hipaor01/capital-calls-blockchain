package store

import (
	"context"
	"crypto/rand"
	"errors"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/hipaor01/capital-calls-blockchain/backend/internal/domain"
)

// testDatabase creates an empty database on the server of TEST_DATABASE_URL and drops it after the test.
func testDatabase(t *testing.T) string {
	t.Helper()
	server := os.Getenv("TEST_DATABASE_URL")
	if server == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	admin, err := pgx.Connect(t.Context(), server)
	if err != nil {
		t.Fatal(err)
	}
	name := "test_" + strings.ToLower(rand.Text())
	if _, err := admin.Exec(t.Context(), "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// t.Context() is already cancelled here.
		if _, err := admin.Exec(context.Background(), "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Error(err)
		}
		_ = admin.Close(context.Background())
	})
	u, err := url.Parse(server)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	return u.String()
}

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.Context(), testDatabase(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func deployment() domain.Deployment {
	return domain.Deployment{
		ChainID:    11155111,
		Fund:       common.HexToAddress("0xf0"),
		Token:      common.HexToAddress("0x70"),
		Treasury:   common.HexToAddress("0x7e"),
		StartBlock: 100,
		ABIHash:    common.HexToHash("0xab"),
	}
}

func TestOpenFromSeveralProcesses(t *testing.T) {
	database := testDatabase(t)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			s, err := Open(t.Context(), database)
			if err != nil {
				t.Error(err)
				return
			}
			s.Close()
		})
	}
	wg.Wait()
}

func TestMigrationsAreReversible(t *testing.T) {
	s := openTestStore(t)
	m, err := newMigrator(s.pool)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if err := m.Down(); err != nil {
		t.Fatal(err)
	}
	if err := m.Up(); err != nil {
		t.Fatal(err)
	}
}

func TestRegisterDeployment(t *testing.T) {
	s := openTestStore(t)
	first, err := s.RegisterDeployment(t.Context(), deployment())
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.RegisterDeployment(t.Context(), deployment())
	if err != nil || again != first {
		t.Errorf("registering again: got ID %d and error %v, want ID %d", again, err, first)
	}

	otherChain := deployment()
	otherChain.ChainID = 1337
	if id, err := s.RegisterDeployment(t.Context(), otherChain); err != nil || id == first {
		t.Errorf("same address on another chain: got ID %d and error %v", id, err)
	}

	changed := deployment()
	changed.StartBlock++
	if _, err := s.RegisterDeployment(t.Context(), changed); err == nil {
		t.Error("a different start block was accepted")
	}
}

// The schema itself must reject duplicates, whatever the indexer does.
func TestIngestionConstraints(t *testing.T) {
	s := openTestStore(t)
	id, err := s.RegisterDeployment(t.Context(), deployment())
	if err != nil {
		t.Fatal(err)
	}
	blockA, blockB, tx := common.HexToHash("0xa"), common.HexToHash("0xb"), common.HexToHash("0xc")

	insertBlock := func(hash common.Hash) error {
		_, err := s.pool.Exec(t.Context(), `
			INSERT INTO blocks (deployment_id, hash, parent_hash, number, block_timestamp)
			VALUES ($1, $2, $3, 100, now())`, id, hash, common.Hash{})
		return err
	}
	insertLog := func(block common.Hash, logIndex int) error {
		_, err := s.pool.Exec(t.Context(), `
			INSERT INTO raw_logs (deployment_id, block_hash, tx_hash, tx_index, log_index, address, topics, data)
			VALUES ($1, $2, $3, 0, $4, $5, $6, '')`,
			id, block, tx, logIndex, deployment().Fund, [][]byte{common.HexToHash("0x1").Bytes()})
		return err
	}
	expect := func(what string, err error, code string) {
		t.Helper()
		var pgErr *pgconn.PgError
		if code == "" && err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		if code != "" && (!errors.As(err, &pgErr) || pgErr.Code != code) {
			t.Fatalf("%s: got %v, want SQLSTATE %s", what, err, code)
		}
	}
	const unique, foreignKey = "23505", "23503"

	expect("log without its block", insertLog(blockA, 0), foreignKey)
	expect("block", insertBlock(blockA), "")
	expect("log", insertLog(blockA, 0), "")
	expect("another log of the same transaction", insertLog(blockA, 1), "")
	expect("repeated log", insertLog(blockA, 0), unique)
	expect("second canonical block at the same height", insertBlock(blockB), unique)

	_, err = s.pool.Exec(t.Context(), `UPDATE blocks SET canonical = false WHERE hash = $1`, blockA)
	expect("orphan the first block", err, "")
	expect("replacement block", insertBlock(blockB), "")
	expect("same transaction in the replacement block", insertLog(blockB, 0), "")
}
