package iface

import "github.com/sirus20x6/adamaton-core/p2p/types"

type ComputeProvider interface {
	Quote(job types.Job) (price types.Money, accept bool)
	Run(job types.Job) (types.JobReceipt, error)
}
