package chainreg

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/btcsuite/btcd/btcjson"
	"github.com/btcsuite/btcd/rpcclient"
	"github.com/btcsuite/btcd/wire"
)

// submitPackage calls Bitcoin Core's submitpackage RPC through the bitcoind
// client already owned by the partial chain control. The v0.21 branch's btcd
// dependency defines the command and response types, but predates the typed
// rpcclient helper added alongside btcwallet v0.18, so the backport performs
// the small amount of request/response adaptation locally.
func submitPackage(client *rpcclient.Client, txns []*wire.MsgTx,
	maxFeeRate *float64) (*btcjson.SubmitPackageResult, error) {

	rawTxns := make([]string, 0, len(txns))
	for i, tx := range txns {
		if tx == nil {
			return nil, fmt.Errorf(
				"package transaction %d is nil", i,
			)
		}

		var buf bytes.Buffer
		if err := tx.Serialize(&buf); err != nil {
			return nil, fmt.Errorf("serialize package transaction "+
				"%d: %w", i, err)
		}

		rawTxns = append(rawTxns, hex.EncodeToString(buf.Bytes()))
	}

	cmd := btcjson.NewJsonSubmitPackageCmd(rawTxns, maxFeeRate, nil)
	response, err := rpcclient.ReceiveFuture(client.SendCmd(cmd))
	if err != nil {
		return nil, err
	}

	var result btcjson.SubmitPackageResult
	if err := json.Unmarshal(response, &result); err != nil {
		return nil, fmt.Errorf("decode submitpackage response: %w", err)
	}

	return &result, nil
}
