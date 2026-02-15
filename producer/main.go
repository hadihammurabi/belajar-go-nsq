package main

import (
	"app/pkg"
	"cmp"
	"flag"
	"time"

	"github.com/nsqio/go-nsq"
)

func main() {
	flagTopic := flag.String("topic", "", "topic name")
	flagBody := flag.String("body", "", "body content")
	flag.Parse()

	c := nsq.NewConfig()
	producer, err := nsq.NewProducer(pkg.NSQD, c)
	pkg.PanicOrSkip(err)

	err = producer.Ping()
	pkg.PanicOrSkip(err)

	topic := cmp.Or(*flagTopic, "")
	body := []byte(cmp.Or(*flagBody, ""))
	duration := 5 * time.Second
	err = producer.DeferredPublish(topic, duration, body)
	pkg.PanicOrSkip(err)
}
