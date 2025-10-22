package main

import (
	"fmt"
	"notification/internal/config/transactionprocess"
	"notification/internal/kafka"
)


func main(){
	fmt.Println("Notification  Event recevied....")

	reader := kafka.KafkaConsumer()

	defer reader.Close()

	transactionprocess.ReadFromTopic(reader)
}
