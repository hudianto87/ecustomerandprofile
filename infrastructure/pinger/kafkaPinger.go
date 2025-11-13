package infrastructurepinger

import (
	"context"
	"net"

	"github.com/segmentio/kafka-go"
)

type KafkaPinger struct {
	address   string
	topic     string
	kafkaconn *kafka.Conn
}

func NewKafkaPinger(address string, topic string, kafkaconn *kafka.Conn) *KafkaPinger {
	return &KafkaPinger{address, topic, kafkaconn}
}

func (p *KafkaPinger) Ping(ctx context.Context) error {
	conn, err := net.Dial("tcp", p.address)
	defer func() {
		if conn != nil {
			conn.Close()
		}
	}()

	if err != nil {
		return err
	}

	p.kafkaconn = kafka.NewConn(conn, p.topic, 0)
	_, err = p.kafkaconn.Brokers()
	if err != nil {
		return err
	}

	return nil
}
