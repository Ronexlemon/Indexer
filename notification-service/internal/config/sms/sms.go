package sms

import (
	"fmt"
	"time"
)


func SendEmailNotification(blockNumber int64){
	fmt.Println("Sending Email to block: ",blockNumber)
	time.Sleep(time.Second *5)
}