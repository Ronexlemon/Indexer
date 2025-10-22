package config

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

