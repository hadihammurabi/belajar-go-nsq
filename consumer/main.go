package main

import (
	"app/pkg"
	"cmp"
	"encoding/json"
	"flag"
	"os"

	"github.com/nsqio/go-nsq"
)

type NotificationHandler struct{}

func (NotificationHandler) HandleMessage(m *nsq.Message) error {
	return json.NewEncoder(os.Stdout).Encode(map[string]any{
		"timestamp": m.Timestamp,
		"body":      string(m.Body),
	})
}

func main() {
	flagTopic := flag.String("topic", "", "topic name")
	flagChannel := flag.String("channel", "", "channel name")
	flag.Parse()

	c := nsq.NewConfig()
	consumer, err := nsq.NewConsumer(cmp.Or(*flagTopic, ""), cmp.Or(*flagChannel, ""), c)
	pkg.PanicOrSkip(err)

	consumer.AddHandler(NotificationHandler{})

	err = consumer.ConnectToNSQD(pkg.NSQD)
	pkg.PanicOrSkip(err)

	<-consumer.StopChan
}
