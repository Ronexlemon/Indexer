package kafka

import (
	kafka "github.com/segmentio/kafka-go"
	"os"
)

//load ENv
func GetENV(k,def string) string{
	if v :=os.Getenv(k); v !=""{
		return v

	}
	return def
}

func brokerandTopic()(string,string){
	broker := GetENV("KAFKA_BROKER","kafka:29092")
	topic := GetENV("KAFKA_TOPIC","blockchain-events")
	return broker,topic
}

func KafkaProducer()*kafka.Writer{
	broker,topic := brokerandTopic()

	return kafka.NewWriter(kafka.WriterConfig{
		Brokers: []string{broker},
		Topic: topic,
	})
	

}