package server

import (
	"time"

	"github.com/kaspanet/kaspad/infrastructure/network/rpcclient"
)

func connectToRPC(rpcAddress string, timeout uint32) (*rpcclient.RPCClient, error) {
	rpcClient, err := rpcclient.NewRPCClient(rpcAddress)
	if err != nil {
		return nil, err
	}

	if timeout != 0 {
		rpcClient.SetTimeout(time.Duration(timeout) * time.Second)
	}

	return rpcClient, err
}
