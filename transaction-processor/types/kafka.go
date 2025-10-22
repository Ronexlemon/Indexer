package types

import "time"





type BlockChainIndexer struct{
	 BlockCreated string  `json:"block_created"`
	 BlockNumber  int64  `json:"block_number"`
	 TimpeStamp  time.Time    `json:"timestamp"`
}


type ProcessedEvents struct{
	BlockCreated string  `json:"block_created"`
	BlockNumber  int64  `json:"block_number"`
	TimpeStamp  time.Time    `json:"timestamp"`
}