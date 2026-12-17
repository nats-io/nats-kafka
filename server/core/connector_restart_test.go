/*
 * Copyright 2026 The NATS Authors
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package core

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nats-io/nats-kafka/server/conf"
	"github.com/nats-io/nats-kafka/server/kafka"
	"github.com/stretchr/testify/require"
)

// failingConsumer fails every Fetch, like a consumer whose broker went away.
type failingConsumer struct{}

func (failingConsumer) Fetch(context.Context) (kafka.Message, error) {
	return kafka.Message{}, errors.New("kafka: client has run out of available brokers to talk to")
}
func (failingConsumer) Commit(context.Context, kafka.Message) error { return nil }
func (failingConsumer) GroupMode() bool                             { return true }
func (failingConsumer) Close() error                                { return nil }

// A Kafka fetch error must queue the real connector for restart. Queuing the
// embedded BridgeConnector instead made the restart a no-op: the connector
// logged "trying to restart" and then stopped reading from Kafka for good.
func TestKafkaFetchErrorRestartsRealConnector(t *testing.T) {
	for name, newConnector := range map[string]func(*NATSKafkaBridge, conf.ConnectorConfig) Connector{
		"KafkaToNATS":      NewKafka2NATSConnector,
		"KafkaToJetStream": NewKafka2JetStreamConnector,
	} {
		t.Run(name, func(t *testing.T) {
			bridge := NewNATSKafkaBridge()
			bridge.running = true
			bridge.reconnect = map[string]Connector{}
			// Keep the reconnect timer from firing during the test.
			bridge.config.ReconnectInterval = int(time.Hour / time.Millisecond)
			defer bridge.stopReconnectTimer()

			owner := newConnector(bridge, conf.ConnectorConfig{ID: "c1", Topic: "t", Subject: "s"})
			var base *BridgeConnector
			switch c := owner.(type) {
			case *Kafka2NATSConnector:
				base = &c.BridgeConnector
			case *Kafka2JetStreamConnector:
				base = &c.BridgeConnector
			default:
				t.Fatalf("unexpected connector type %T", owner)
			}

			_, err := base.setUpListener(owner, failingConsumer{}, func(kafka.Message) error { return nil })
			require.NoError(t, err)

			require.Eventually(t, func() bool {
				bridge.reconnectLock.Lock()
				defer bridge.reconnectLock.Unlock()
				return bridge.reconnect["c1"] != nil
			}, 5*time.Second, 10*time.Millisecond)

			bridge.reconnectLock.Lock()
			queued := bridge.reconnect["c1"]
			bridge.reconnectLock.Unlock()
			require.Same(t, owner, queued, "the bridge must restart the real connector, got %T", queued)
		})
	}
}
