package ingestion

import (
	"context"
	"fmt"
	"log"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"sistem-icu-backend/internal/parser"
)

// MQTTSubscriber handles connecting to an MQTT broker and ingesting data.
type MQTTSubscriber struct {
	BrokerURL string
	Topic     string
	ClientID  string
	EventBus  MainEventBus
	client    mqtt.Client
}

// Start connects to the MQTT broker, subscribes to the topic, and blocks until the context is canceled.
func (s *MQTTSubscriber) Start(ctx context.Context) error {
	opts := mqtt.NewClientOptions().AddBroker(s.BrokerURL).SetClientID(s.ClientID)

	opts.SetKeepAlive(2 * time.Second)
	opts.SetPingTimeout(1 * time.Second)

	// Reconnection options
	opts.SetAutoReconnect(true)
	opts.SetMaxReconnectInterval(10 * time.Second)

	opts.SetConnectionLostHandler(func(c mqtt.Client, err error) {
		log.Printf("MQTT connection lost: %v", err)
	})

	opts.SetOnConnectHandler(func(c mqtt.Client) {
		log.Printf("MQTT connected. Subscribing to %s", s.Topic)

		// Message handler
		handler := func(client mqtt.Client, msg mqtt.Message) {
			s.handleMessage(ctx, msg)
		}

		token := c.Subscribe(s.Topic, 1, handler)
		token.Wait()
		if token.Error() != nil {
			log.Printf("Error subscribing to topic: %v", token.Error())
		} else {
			log.Printf("Subscribed to topic: %s", s.Topic)
		}
	})

	s.client = mqtt.NewClient(opts)

	token := s.client.Connect()
	token.Wait()
	if token.Error() != nil {
		return fmt.Errorf("failed to connect to MQTT broker at %s: %w", s.BrokerURL, token.Error())
	}

	log.Printf("MQTT Subscriber started, broker: %s, topic: %s", s.BrokerURL, s.Topic)

	// Block until context is canceled
	<-ctx.Done()
	log.Println("Shutting down MQTT subscriber...")
	s.client.Disconnect(250)
	return nil
}

// handleMessage parses the MQTT payload and publishes it to the Event Bus.
func (s *MQTTSubscriber) handleMessage(ctx context.Context, msg mqtt.Message) {
	topic := msg.Topic()

	// Create a dummy parser for this message
	// In a real system, we might extract bed ID from the topic or payload
	p := parser.NewDummyParser(topic, fmt.Sprintf("pat-%s", topic))

	result, err := p.Parse(msg.Payload())
	if err != nil {
		log.Printf("Error parsing MQTT data from topic %s: %v", topic, err)
		return
	}

	// Publish to Main Event Bus
	for _, numeric := range result.Numerics {
		select {
		case s.EventBus.Numerics <- numeric:
		case <-ctx.Done():
			return
		default:
			log.Printf("Warning: Numerics channel full, dropping MQTT data from %s", topic)
		}
	}

	for _, waveform := range result.Waveforms {
		select {
		case s.EventBus.Waveforms <- waveform:
		case <-ctx.Done():
			return
		default:
			log.Printf("Warning: Waveforms channel full, dropping MQTT data from %s", topic)
		}
	}
}
