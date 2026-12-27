package chain

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"

	"github.com/hipaor01/capital-calls-blockchain/backend/internal/chain/contracts"
	"github.com/hipaor01/capital-calls-blockchain/backend/internal/domain"
)

const (
	testChainID     = 1337
	testDeployBlock = 100
)

var (
	fund     = common.HexToAddress("0xf0")
	token    = common.HexToAddress("0x70")
	treasury = common.HexToAddress("0x7e")
)

// fakeRPC serves one fund, deployed at testDeployBlock.
func fakeRPC(t *testing.T) string {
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
	client, err := Dial(t.Context(), fakeRPC(t), testChainID)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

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
