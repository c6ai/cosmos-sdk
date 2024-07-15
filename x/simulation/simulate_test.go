package simulation

import (
	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"math/rand"
	"testing"
	"time"
)

func TestRunQueuedTimeOperations(t *testing.T) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	ctx := sdk.Context{}
	lw := NewLogWriter(true)
	noopEvent := func(route, op, evResult string) {}
	var acc []simulation.Account
	noOp := simulation.FutureOperation{
		Op: func(gotR *rand.Rand, gotApp *baseapp.BaseApp, ctx sdk.Context, accounts []simulation.Account, chainID string) (OperationMsg simulation.OperationMsg, futureOps []simulation.FutureOperation, err error) {
			return simulation.OperationMsg{}, nil, nil
		},
	}
	futureOp := simulation.FutureOperation{
		Op: func(gotR *rand.Rand, gotApp *baseapp.BaseApp, ctx sdk.Context, accounts []simulation.Account, chainID string) (OperationMsg simulation.OperationMsg, futureOps []simulation.FutureOperation, err error) {
			return simulation.OperationMsg{}, []simulation.FutureOperation{noOp}, nil
		},
	}

	specs := map[string]struct {
		queueOps []simulation.FutureOperation
		expOps   []simulation.FutureOperation
	}{
		"empty": {},
		"single": {
			queueOps: []simulation.FutureOperation{noOp},
		},
		"multi": {
			queueOps: []simulation.FutureOperation{noOp, noOp},
		},
		"future op": {
			queueOps: []simulation.FutureOperation{futureOp},
			expOps:   []simulation.FutureOperation{noOp},
		},
	}
	for name, spec := range specs {
		t.Run(name, func(t *testing.T) {
			expOps := len(spec.queueOps)
			n, fOps := runQueuedTimeOperations(t, &spec.queueOps, 0, time.Now(), r, nil, ctx, acc, lw, noopEvent, false, "testing")
			require.Equal(t, expOps, n)
			assert.Empty(t, spec.queueOps)
			assert.Equal(t, spec.expOps, fOps)
		})
	}
}
