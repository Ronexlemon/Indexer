package types

import "time"





type TransactionProcessed struct{
	 BlockCreated string  `json:"block_created"`
	 BlockNumber  int64  `json:"block_number"`
	 TimpeStamp  time.Time    `json:"timestamp"`
}