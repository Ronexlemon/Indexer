package kafka

import (
	//kafka "github.com/segmentio/kafka-go"
	"os"
)

//load ENv
func GetENV(k,def string) string{
	if v :=os.Getenv(k); v !=""{
		return v

	}
	return def
}



// func KafkaProducer()*kafka.Writer{
// 	broker,_,outTopic,_ := brokerInTopicOutTopicGroupId()

// 	return kafka.NewWriter(kafka.WriterConfig{
// 		Brokers: []string{broker},
// 		Topic: outTopic,
// 		Async: false,
// 	})
	

// }