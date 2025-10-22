package main

import (
	
	"docker-go/internal/config/blockchain"
	"docker-go/internal/kafka"
)


func main(){
	writer := kafka.KafkaProducer()

	defer writer.Close()

	blockchain.WriteTopic(writer)

}