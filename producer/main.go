package main

import (
	"app/pkg"
	"cmp"
	"flag"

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

	err = producer.Publish(cmp.Or(*flagTopic, ""), []byte(cmp.Or(*flagBody, "")))
	pkg.PanicOrSkip(err)
}
