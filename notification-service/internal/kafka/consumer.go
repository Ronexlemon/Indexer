package kafka

import (
	kafka "github.com/segmentio/kafka-go"	
)

//load ENv


func brokerInTopicOutTopicGroupId()(string,string,string){
	broker := GetENV("KAFKA_BROKER","kafka:29092")
	inTopic := GetENV("KAFKA_IN_TOPIC","processed-transactions")
	//outTopic := GetENV("KAFKA_OUT_TOPIC","processed-transactions")
	groupId := GetENV("KAFKA_GROUP","notification-service")
	return broker,inTopic,groupId
}

func KafkaConsumer()*kafka.Reader{
	broker,inTopic,groupId := brokerInTopicOutTopicGroupId()

	return kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{broker},
		Topic: inTopic,
		GroupID: groupId,
		MinBytes: 1,
		MaxBytes: 10e6,
	})
	

}