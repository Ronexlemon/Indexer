package main

import (
	"fmt"
	txprocess "transaction-prop/internal/config/txProcess"
	"transaction-prop/internal/kafka"
)


func main(){
	fmt.Println("Transaction processor ....")
	reader :=kafka.KafkaConsumer()
	writer := kafka.KafkaProducer()

	txprocess.ReadAndWriteTopic(writer,reader)
}
