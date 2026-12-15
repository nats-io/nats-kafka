/*
 * Copyright 2019-2021 The NATS Authors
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
	"testing"
	"time"

	"github.com/nats-io/nats-kafka/server/conf"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nuid"
	"github.com/stretchr/testify/require"
)

func TestSimpleSendOnKafkaReceiveOnJetStream(t *testing.T) {
	subject := nuid.Next()
	topic := nuid.Next()
	msg := "hello world"

	connect := []conf.ConnectorConfig{
		{
			Type:    "KafkaToJetStream",
			Subject: subject,
			Topic:   topic,
		},
	}

	tbs, err := StartTestEnvironment(connect)
	require.NoError(t, err)
	defer tbs.Close()

	tbs.Bridge.checkConnections()

	done := make(chan string)

	sub, err := tbs.JS.Subscribe(subject, func(msg *nats.Msg) {
		done <- string(msg.Data)
	})
	require.NoError(t, err)
	defer sub.Unsubscribe()

	err = tbs.SendMessageToKafka(topic, []byte(msg), 5000)
	require.NoError(t, err)

	received := tbs.WaitForIt(1, done)
	require.Equal(t, msg, received)

	stats := tbs.Bridge.SafeStats()
	connStats := stats.Connections[0]
	require.Equal(t, int64(1), connStats.MessagesIn)
	require.Equal(t, int64(1), connStats.MessagesOut)
	require.Equal(t, int64(len([]byte(msg))), connStats.BytesIn)
	require.Equal(t, int64(len([]byte(msg))), connStats.BytesOut)
	require.Equal(t, int64(1), connStats.Connects)
	require.Equal(t, int64(0), connStats.Disconnects)
	require.True(t, connStats.Connected)
}

func TestSimpleSASLSendOnKafkaReceiveOnJetStream(t *testing.T) {
	subject := nuid.Next()
	topic := nuid.Next()
	msg := "hello world"

	connect := []conf.ConnectorConfig{
		{
			Type:    "KafkaToJetStream",
			Subject: subject,
			Topic:   topic,
			SASL: conf.SASL{
				User:     saslUser,
				Password: saslPassword,
			},
		},
	}

	tbs, err := StartSASLTestEnvironment(connect)
	require.NoError(t, err)
	defer tbs.Close()

	tbs.Bridge.checkConnections()

	done := make(chan string)

	sub, err := tbs.JS.Subscribe(subject, func(msg *nats.Msg) {
		done <- string(msg.Data)
	})
	require.NoError(t, err)
	defer sub.Unsubscribe()

	err = tbs.SendMessageToKafka(topic, []byte(msg), 5000)
	require.NoError(t, err)

	received := tbs.WaitForIt(1, done)
	require.Equal(t, msg, received)

	stats := tbs.Bridge.SafeStats()
	connStats := stats.Connections[0]
	require.Equal(t, int64(1), connStats.MessagesIn)
	require.Equal(t, int64(1), connStats.MessagesOut)
	require.Equal(t, int64(len([]byte(msg))), connStats.BytesIn)
	require.Equal(t, int64(len([]byte(msg))), connStats.BytesOut)
	require.Equal(t, int64(1), connStats.Connects)
	require.Equal(t, int64(0), connStats.Disconnects)
	require.True(t, connStats.Connected)
}

func TestSimpleSendOnKafkaReceiveOnJetStreamWithGroup(t *testing.T) {
	if testing.Short() {
		t.SkipNow()
	}

	subject := nuid.Next()
	topic := nuid.Next()
	group := "group-1"
	msg := "hello world"

	connect := []conf.ConnectorConfig{
		{
			Type:    "KafkaToJetStream",
			Subject: subject,
			Topic:   topic,
			GroupID: group,
		},
	}

	tbs, err := StartTestEnvironment(connect)
	require.NoError(t, err)
	defer tbs.Close()

	// This test almost always fails if we don't wait a bit here.
	// It has probably something to do with some initialization in Kafka,
	// but I am not sure what. This delay is not bullet proof but at least helps.
	time.Sleep(time.Second)

	done := make(chan string)

	sub, err := tbs.JS.Subscribe(subject, func(msg *nats.Msg) {
		done <- string(msg.Data)
	})
	require.NoError(t, err)
	defer sub.Unsubscribe()

	err = tbs.SendMessageToKafka(topic, []byte(msg), 5000)
	require.NoError(t, err)

	received := tbs.WaitForIt(1, done)
	require.Equal(t, msg, received)

	stats := tbs.Bridge.SafeStats()
	connStats := stats.Connections[0]
	require.Equal(t, int64(1), connStats.MessagesIn)
	require.Equal(t, int64(1), connStats.MessagesOut)
	require.Equal(t, int64(len([]byte(msg))), connStats.BytesIn)
	require.Equal(t, int64(len([]byte(msg))), connStats.BytesOut)
	require.Equal(t, int64(1), connStats.Connects)
	require.Equal(t, int64(0), connStats.Disconnects)
	require.True(t, connStats.Connected)
}

func TestSimpleSASLSendOnKafkaReceiveOnJetStreamWithGroup(t *testing.T) {
	if testing.Short() {
		t.SkipNow()
	}

	subject := nuid.Next()
	topic := nuid.Next()
	group := "group-1"
	msg := "hello world"

	connect := []conf.ConnectorConfig{
		{
			Type:    "KafkaToJetStream",
			Subject: subject,
			Topic:   topic,
			GroupID: group,
			SASL: conf.SASL{
				User:     saslUser,
				Password: saslPassword,
			},
		},
	}

	tbs, err := StartSASLTestEnvironment(connect)
	require.NoError(t, err)
	defer tbs.Close()

	done := make(chan string)

	sub, err := tbs.NC.Subscribe(subject, func(msg *nats.Msg) {
		done <- string(msg.Data)
	})
	require.NoError(t, err)
	defer sub.Unsubscribe()

	err = tbs.SendMessageToKafka(topic, []byte(msg), 5000)
	require.NoError(t, err)

	received := tbs.WaitForIt(1, done)
	require.Equal(t, msg, received)

	stats := tbs.Bridge.SafeStats()
	connStats := stats.Connections[0]
	require.Equal(t, int64(1), connStats.MessagesIn)
	require.Equal(t, int64(1), connStats.MessagesOut)
	require.Equal(t, int64(len([]byte(msg))), connStats.BytesIn)
	require.Equal(t, int64(len([]byte(msg))), connStats.BytesOut)
	require.Equal(t, int64(1), connStats.Connects)
	require.Equal(t, int64(0), connStats.Disconnects)
	require.True(t, connStats.Connected)
}

func TestSimpleSendOnQueueReceiveOnJetStreamWithTLS(t *testing.T) {
	subject := nuid.Next()
	topic := nuid.Next()
	msg := "hello world"

	connect := []conf.ConnectorConfig{
		{
			Type:    "KafkaToJetStream",
			Subject: subject,
			Topic:   topic,
		},
	}

	tbs, err := StartTLSTestEnvironment(connect)
	require.NoError(t, err)
	defer tbs.Close()

	done := make(chan string)

	sub, err := tbs.JS.Subscribe(subject, func(msg *nats.Msg) {
		done <- string(msg.Data)
	})
	require.NoError(t, err)
	defer sub.Unsubscribe()

	err = tbs.SendMessageToKafka(topic, []byte(msg), 5000)
	require.NoError(t, err)

	received := tbs.WaitForIt(1, done)
	require.Equal(t, msg, received)
}

// A message that cannot be published to JetStream must be delivered once
// publishing works again, without replaying what was already delivered.
func TestKafkaToJetStreamRetriesFailedPublish(t *testing.T) {
	subject := nuid.Next()
	topic := nuid.Next()
	stream := nuid.Next()

	connect := []conf.ConnectorConfig{
		{
			Type:    "KafkaToJetStream",
			Subject: subject,
			Topic:   topic,
		},
	}

	tbs, err := StartTestEnvironmentInfrastructure(false, false, []string{topic})
	require.NoError(t, err)
	defer tbs.Close()

	streamConfig := &nats.StreamConfig{Name: stream, Subjects: []string{subject}}
	_, err = tbs.JS.AddStream(streamConfig)
	require.NoError(t, err)
	require.NoError(t, tbs.StartBridge(connect))

	msgs := func() uint64 {
		si, err := tbs.JS.StreamInfo(stream)
		if err != nil {
			return 0
		}
		return si.State.Msgs
	}

	require.NoError(t, tbs.SendMessageToKafka(topic, []byte("one"), 5000))
	require.Eventually(t, func() bool { return msgs() == 1 }, 10*time.Second, 50*time.Millisecond)

	// With no stream the publish fails.
	require.NoError(t, tbs.JS.DeleteStream(stream))
	require.NoError(t, tbs.SendMessageToKafka(topic, []byte("two"), 5000))
	require.Eventually(t, func() bool {
		return tbs.Bridge.SafeStats().Connections[0].MessagesIn == 2
	}, 10*time.Second, 50*time.Millisecond)

	_, err = tbs.JS.AddStream(streamConfig)
	require.NoError(t, err)
	require.Eventually(t, func() bool { return msgs() >= 1 }, 20*time.Second, 50*time.Millisecond)
	time.Sleep(time.Second)

	require.Equal(t, uint64(1), msgs())
	m, err := tbs.JS.GetMsg(stream, 1)
	require.NoError(t, err)
	require.Equal(t, "two", string(m.Data))
}
