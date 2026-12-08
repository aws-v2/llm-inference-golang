package nats

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

type Publisher struct {
	conn   *nats.Conn
	prefix string
}

func NewPublisher(conn *nats.Conn, prefix string) *Publisher {
	return &Publisher{
		conn:   conn,
		prefix: prefix,
	}
}

// Request-response (used for inference)
func (p *Publisher) Request(subject string, payload interface{}) ([]byte, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	// dev.v1.s3.create_presigned_url

	fullSubject := fmt.Sprintf("%s.%s", p.prefix, subject)
	log.Println("Full subject:", fullSubject)
	log.Println("Full payload:", string(data))

	msg, err := p.conn.Request(fullSubject, data, time.Second*30)
	if err != nil {
		fmt.Printf("\nthe error in [.conn] %v", err)
		return nil, err
	}
	fmt.Printf("\nconn passed here")

	return msg.Data, nil
}

// Fire-and-forget (for events like "model.registered")
func (p *Publisher) Publish(subject string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	fullSubject := fmt.Sprintf("%s.%s", p.prefix, subject)

	return p.conn.Publish(fullSubject, data)
}

// PublishJetStream waits for a JetStream acknowledgement. The caller is
// responsible for retaining or marking the source row delivered only after this returns nil.
func (p *Publisher) PublishJetStream(subject string, payload []byte) error {
	fullSubject := fmt.Sprintf("%s.%s", p.prefix, subject)
	js, err := p.conn.JetStream()
	if err != nil {
		return err
	}
	_, err = js.Publish(fullSubject, payload)
	return err
}

func (p *Publisher) PublishJetStreamFullSubject(fullSubject string, payload []byte) error {
	js, err := p.conn.JetStream()
	if err != nil {
		return err
	}
	_, err = js.Publish(fullSubject, payload)
	return err
}
