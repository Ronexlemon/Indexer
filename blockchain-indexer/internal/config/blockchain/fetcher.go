package blockchain

import (
	"context"
	"docker-go/pkg/types"
	"encoding/json"
	"fmt"
	"log"
	"time"

	kafka "github.com/segmentio/kafka-go"
)

func fetchData()*types.BlockChainIndexer{
	blockNumber := int64(123456)
	blockHash := fmt.Sprintf("0x%x", blockNumber) 

	event := &types.BlockChainIndexer{
		BlockCreated: blockHash,
		BlockNumber:  blockNumber,
		TimpeStamp:    time.Now(),
	}

	return event
}


func WriteTopic(writer *kafka.Writer){
	for{
		events := fetchData()

		msgBytes,err := json.Marshal(events)

		if err !=nil{
			log.Fatal("Erroror",err)
		}
		msg:= kafka.Message{
			Key: []byte(time.Now().Format(time.RFC3339)),
			Value: msgBytes,

		}
		err = writer.WriteMessages(context.Background(),msg)
		if err !=nil{
			fmt.Println("Failed to write message",err)
		}else{
			fmt.Println("Produced Event",events.BlockNumber)
		}
		time.Sleep(time.Second*5)

	}

}