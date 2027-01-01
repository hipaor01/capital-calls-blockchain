package chain

import (
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rpc"

	"github.com/hipaor01/capital-calls-blockchain/backend/internal/chain/contracts"
	"github.com/hipaor01/capital-calls-blockchain/backend/internal/domain"
)

const (
	testChainID     = 1337
	testDeployBlock = 100
	testFinalized   = 500
)

var (
	fund     = common.HexToAddress("0xf0")
	token    = common.HexToAddress("0x70")
	treasury = common.HexToAddress("0x7e")
)

func header(number uint64) *types.Header {
	return &types.Header{Number: new(big.Int).SetUint64(number), Difficulty: new(big.Int), Time: number * 12}
}

// matches applies the topic rules of eth_getLogs: an empty position accepts anything.
func matches(topics []common.Hash, filter [][]common.Hash) bool {
	for i, accepted := range filter {
		if len(accepted) > 0 && (i >= len(topics) || !slices.Contains(accepted, topics[i])) {
			return false
		}
	}
	return true
}

// fakeRPC serves the given logs and one fund, deployed at testDeployBlock.
func fakeRPC(t *testing.T, logs ...types.Log) string {
	t.Helper()
	binding := contracts.NewCapitalCalls()
	views := map[string]common.Address{
		hexutil.Encode(binding.PackPaymentToken()): token,
		hexutil.Encode(binding.PackTreasury()):     treasury,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			ID     json.RawMessage
			Method string
			Params []json.RawMessage
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		var result any
		switch request.Method {
		case "eth_chainId":
			result = hexutil.Uint64(testChainID)
		case "eth_getCode":
			var block hexutil.Uint64
			if err := json.Unmarshal(request.Params[1], &block); err != nil {
				t.Error(err)
			}
			code := hexutil.Bytes{}
			if block >= testDeployBlock {
				code = hexutil.Bytes{0x60}
			}
			result = code
		case "eth_call":
			var call struct{ Input string }
			if err := json.Unmarshal(request.Params[0], &call); err != nil {
				t.Error(err)
			}
			address, ok := views[call.Input]
			if !ok {
				t.Errorf("unexpected call data %q", call.Input)
			}
			result = hexutil.Bytes(common.LeftPadBytes(address.Bytes(), 32))
		case "eth_getBlockByNumber":
			var block rpc.BlockNumber
			if err := json.Unmarshal(request.Params[0], &block); err != nil {
				t.Error(err)
			}
			if block == rpc.FinalizedBlockNumber {
				block = testFinalized
			}
			result = header(uint64(block))
		case "eth_getLogs":
			var query struct {
				FromBlock, ToBlock hexutil.Uint64
				Address            []common.Address
				Topics             [][]common.Hash
			}
			if err := json.Unmarshal(request.Params[0], &query); err != nil {
				t.Error(err)
			}
			found := []types.Log{}
			for _, log := range logs {
				if log.BlockNumber >= uint64(query.FromBlock) && log.BlockNumber <= uint64(query.ToBlock) &&
					slices.Contains(query.Address, log.Address) && matches(log.Topics, query.Topics) {
					found = append(found, log)
				}
			}
			result = found
		default:
			t.Errorf("unexpected method %s", request.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": request.ID, "result": result})
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestDialRejectsAnotherChain(t *testing.T) {
	_, err := Dial(t.Context(), fakeRPC(t), 1)
	if err == nil || !strings.Contains(err.Error(), "serves chain 1337, expected 1") {
		t.Errorf("got %v", err)
	}
}

func TestReadDeployment(t *testing.T) {
	client := testClient(t)
	got, err := client.ReadDeployment(t.Context(), fund, testDeployBlock)
	if err != nil {
		t.Fatal(err)
	}
	want := domain.Deployment{
		ChainID: testChainID, Fund: fund, Token: token, Treasury: treasury,
		StartBlock: testDeployBlock, ABIHash: contracts.ABIHash(),
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}

	for _, wrong := range []uint64{0, testDeployBlock - 1, testDeployBlock + 1} {
		if _, err := client.ReadDeployment(t.Context(), fund, wrong); err == nil {
			t.Errorf("start block %d was accepted", wrong)
		}
	}
}

func topic(address common.Address) common.Hash { return common.BytesToHash(address.Bytes()) }

func testLog(address common.Address, block uint64, index uint, topics ...common.Hash) types.Log {
	return types.Log{
		Address: address, Topics: topics, Data: []byte{1},
		BlockNumber: block, BlockHash: header(block).Hash(), Index: index,
	}
}

func testClient(t *testing.T, logs ...types.Log) *Client {
	t.Helper()
	client, err := Dial(t.Context(), fakeRPC(t, logs...), testChainID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.Close)
	return client
}

func TestReadBatch(t *testing.T) {
	investor := topic(common.HexToAddress("0x1"))
	approval := common.HexToHash("0xaa")
	client := testClient(t,
		testLog(token, 110, 7, transferTopic, topic(fund), topic(treasury)), // Withdrawal.
		testLog(fund, 110, 8, common.HexToHash("0xbb")),
		testLog(token, 105, 3, transferTopic, investor, topic(fund)),    // Payment or direct transfer.
		testLog(token, 106, 0, transferTopic, topic(fund), topic(fund)), // Matches both token queries.
		testLog(token, 106, 1, transferTopic, investor, topic(treasury)),
		testLog(token, 106, 2, approval, investor, topic(fund)),
		testLog(fund, 121, 0, common.HexToHash("0xbb")),
	)

	batch, err := client.ReadBatch(t.Context(), domain.Deployment{Fund: fund, Token: token}, 100, 120)
	if err != nil {
		t.Fatal(err)
	}
	var got [][2]uint64
	for _, log := range batch.Logs {
		got = append(got, [2]uint64{log.BlockNumber, uint64(log.Index)})
	}
	if want := [][2]uint64{{105, 3}, {106, 0}, {110, 7}, {110, 8}}; !slices.Equal(got, want) {
		t.Errorf("logs: got %v, want %v", got, want)
	}
	var blocks []uint64
	for _, block := range batch.Blocks {
		blocks = append(blocks, block.Number)
	}
	if want := []uint64{105, 106, 110, 120}; !slices.Equal(blocks, want) {
		t.Errorf("blocks: got %v, want %v", blocks, want)
	}
	if batch.End.Number != 120 || batch.End.Hash != header(120).Hash() {
		t.Errorf("end: got %+v", batch.End)
	}
}

func TestReadBatchRejectsLogsFromAnotherFork(t *testing.T) {
	log := testLog(fund, 110, 0, common.HexToHash("0xbb"))
	log.BlockHash = common.HexToHash("0xbad")
	_, err := testClient(t, log).ReadBatch(t.Context(), domain.Deployment{Fund: fund, Token: token}, 100, 120)
	if err == nil || !strings.Contains(err.Error(), "inconsistent at block 110") {
		t.Errorf("got %v", err)
	}
}

func TestFinalized(t *testing.T) {
	block, err := testClient(t).Finalized(t.Context())
	if err != nil || block.Number != testFinalized {
		t.Errorf("got %+v and error %v", block, err)
	}
}
