// FILE: simulator/internal/kafka/producer.go
package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	kafkago "github.com/segmentio/kafka-go"
)

type Producer struct {
	writers   map[string]*kafkago.Writer
	mu        sync.RWMutex
	brokers   []string
	msgSent   atomic.Int64
	bytesSent atomic.Int64
	errors    atomic.Int64
}

func NewProducer(brokers []string, topics []string) *Producer {
	p := &Producer{
		writers: make(map[string]*kafkago.Writer),
		brokers: brokers,
	}

	for _, topic := range topics {
		p.writers[topic] = &kafkago.Writer{
			Addr:         kafkago.TCP(brokers...),
			Topic:        topic,
			Balancer:     &kafkago.Hash{},
			BatchSize:    100,
			BatchTimeout: 10 * time.Millisecond,
			MaxAttempts:  3,
			WriteTimeout: 10 * time.Second,
			RequiredAcks: kafkago.RequireOne,
			Compression:  kafkago.Snappy,
		}
	}

	return p
}

func (p *Producer) SendEvent(ctx context.Context, topic string, key string, event interface{}) error {
	p.mu.RLock()
	writer, exists := p.writers[topic]
	p.mu.RUnlock()

	if !exists {
		return fmt.Errorf("no writer for topic: %s", topic)
	}

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal error: %w", err)
	}

	writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	msg := kafkago.Message{
		Key:   []byte(key),
		Value: data,
		Time:  time.Now(),
	}

	if err := writer.WriteMessages(writeCtx, msg); err != nil {
		p.errors.Add(1)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("write to %s failed: %w", topic, err)
	}

	p.msgSent.Add(1)
	p.bytesSent.Add(int64(len(data)))
	return nil
}

func (p *Producer) SendEventAsync(ctx context.Context, topic string, key string, event interface{}) {
	go func() {
		_ = p.SendEvent(ctx, topic, key, event)
	}()
}

func (p *Producer) Stats() (sent, bytes, errors int64) {
	return p.msgSent.Load(), p.bytesSent.Load(), p.errors.Load()
}

func (p *Producer) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	var firstErr error
	for topic, writer := range p.writers {
		if err := writer.Close(); err != nil {
			log.Printf("Error closing writer for %s: %v", topic, err)
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}
