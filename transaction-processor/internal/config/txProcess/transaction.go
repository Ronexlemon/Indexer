package txprocess

import (
	"context"
	"transaction-prop/types"
	"encoding/json"
	"fmt"
	
	"time"

	kafka "github.com/segmentio/kafka-go"
)




func ReadAndWriteTopic(writer *kafka.Writer,reader *kafka.Reader){
	for{
		
		m,err := reader.ReadMessage(context.Background())
		if err !=nil{
			fmt.Println("Read Erroror",err)
			time.Sleep(time.Second *1)
			continue
		}
		var be types.BlockChainIndexer

		if err := json.Unmarshal(m.Value,&be);err !=nil{
			fmt.Println("Inavlid message:",err, string(m.Value))
		}
		fmt.Println("Processing Block at", be.BlockNumber, be.TimpeStamp)

		pe := types.ProcessedEvents{
			BlockCreated: "PROCESSED_BLOCK",
			BlockNumber: be.BlockNumber,
			TimpeStamp: be.TimpeStamp,
		}


		msgBytes,err := json.Marshal(pe)
		
		msg:= kafka.Message{
			Key: []byte(time.Now().Format(time.RFC3339)),
			Value: msgBytes,

		}
		err = writer.WriteMessages(context.Background(),msg)
		if err !=nil{
			fmt.Println("Failed to write Processed events",err)
		}else{
			fmt.Println("Produced Processed block for",pe.BlockNumber)
		}
		//time.Sleep(time.Second*5)

	}

}