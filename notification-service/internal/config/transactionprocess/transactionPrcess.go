package transactionprocess

import (
	"context"
	"encoding/json"
	"fmt"
	"notification/internal/config/sms"
	"notification/types"
	"time"

	kafka "github.com/segmentio/kafka-go"
)



func ReadFromTopic(reader *kafka.Reader){
	for {
		m,err := reader.ReadMessage(context.Background())
		if err !=nil{
			fmt.Println("Failed to read from transaction processing:", err)
			time.Sleep(time.Second)
			continue
		}
		var tp types.TransactionProcessed
	if	err = json.Unmarshal(m.Value,&tp); err !=nil{
		fmt.Println("Invalid Message",err,"Raw",string(m.Value))
		continue
	}
	fmt.Println("Pocessed Transaction: ", tp.BlockNumber+1 )
	//simulating pocessing
	sms.SendEmailNotification(tp.BlockNumber)

	}

}