/*
 * Copyright 2019-2022 The NATS Authors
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
 *
 */

package kafka

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/IBM/sarama"
	"github.com/nats-io/nats-kafka/server/conf"
	"github.com/nats-io/nuid"
	"github.com/stretchr/testify/require"

	//lint:ignore SA1019 legacy protobuf v1 API; migration tracked separately
	"github.com/jhump/protoreflect/desc/protoparse"
	//lint:ignore SA1019 legacy protobuf v1 API; migration tracked separately
	"github.com/jhump/protoreflect/dynamic"

	"github.com/linkedin/goavro/v2"
	"github.com/riferrei/srclient"
	"github.com/stretchr/testify/assert"
)

func TestDeserializePayloadAvro(t *testing.T) {
	server := newMockSchemaServer(t)
	defer server.close()

	consumer := saramaConsumer{
		schemaRegistryOn:     true,
		schemaRegistryClient: srclient.CreateSchemaRegistryClient(server.getServerURL()),
		schemaType:           srclient.Avro,
	}

	avroCodec, err := goavro.NewCodec(avroSchema)
	assert.Nil(t, err)
	native, _, err := avroCodec.NativeFromTextual([]byte(avroMessage))
	assert.Nil(t, err)
	avroBytes, err := avroCodec.BinaryFromNative(nil, native)
	assert.Nil(t, err)

	schemaIDBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(schemaIDBytes, uint32(avroSchemaID))

	var payload []byte
	payload = append(payload, byte(0))
	payload = append(payload, schemaIDBytes...)
	payload = append(payload, avroBytes...)

	_, err = consumer.deserializePayload(payload)
	assert.Nil(t, err)
}

func TestDeserializePayloadJson(t *testing.T) {
	server := newMockSchemaServer(t)
	defer server.close()

	consumer := &saramaConsumer{
		schemaRegistryOn:     true,
		schemaRegistryClient: srclient.CreateSchemaRegistryClient(server.getServerURL()),
		schemaType:           srclient.Json,
	}

	schemaIDBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(schemaIDBytes, uint32(jsonSchemaID))

	var payload []byte
	payload = append(payload, byte(0))
	payload = append(payload, schemaIDBytes...)
	payload = append(payload, []byte(jsonMessage)...)

	_, err := consumer.deserializePayload(payload)
	assert.Nil(t, err)
}

func TestDeserializePayloadProtobuf(t *testing.T) {
	server := newMockSchemaServer(t)
	defer server.close()

	consumer := &saramaConsumer{
		schemaRegistryOn:     true,
		schemaRegistryClient: srclient.CreateSchemaRegistryClient(server.getServerURL()),
		schemaType:           srclient.Protobuf,
		pbDeserializer:       newDeserializer(),
	}

	schemaIDBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(schemaIDBytes, uint32(protobufSchemaID))

	msgIndexBytes := make([]byte, 16)
	length := binary.PutVarint(msgIndexBytes, 1)
	binary.PutVarint(msgIndexBytes[length:], 0)

	protoBytes, err := createProtobufMessage()
	assert.Nil(t, err)

	var payload []byte
	payload = append(payload, byte(0))
	payload = append(payload, schemaIDBytes...)
	payload = append(payload, msgIndexBytes...)
	payload = append(payload, protoBytes...)

	_, err = consumer.deserializePayload(payload)
	assert.Nil(t, err)
}

func TestConvertToMsgHeaderOK(t *testing.T) {

	var consumerHdrs = make([]*sarama.RecordHeader, 3)
	for i, element := range consumerHdrs {
		keyString := fmt.Sprintf("key-%d", i)
		valueString := fmt.Sprintf("value-%d", i)
		var entry = sarama.RecordHeader{
			Key:   []byte(keyString),
			Value: []byte(valueString),
		}
		element = &entry
		consumerHdrs[i] = element
	}

	sc := saramaConsumer{}
	var messageHeaders = sc.convertToMessageHeaders(consumerHdrs)
	require.Equal(t, len(messageHeaders), len(consumerHdrs))
	for i, element := range messageHeaders {
		require.Equal(t, string(consumerHdrs[i].Value), string(element.Value))
		require.Equal(t, string(consumerHdrs[i].Key), string(element.Key))
	}
}
func TestConvertToMsgHeaderNull(t *testing.T) {

	sc := saramaConsumer{}
	var messageHeaders = sc.convertToMessageHeaders(nil)
	require.Equal(t, []sarama.RecordHeader([]sarama.RecordHeader{}), messageHeaders)
}

func createProtobufMessage() ([]byte, error) {
	errorReporter := func(err protoparse.ErrorWithPos) error {
		position := err.GetPosition()
		return fmt.Errorf("unable to parse file descriptor %s %d: %w", position.Filename, position.Line, err.Unwrap())
	}

	nanoTs := strconv.FormatInt(time.Now().UnixNano(), 10)
	schemaFileName := "test-" + nanoTs + ".proto"
	file, err := os.CreateTemp("", schemaFileName)
	if err != nil {
		return nil, err
	}

	_, err = file.WriteString(protobufSchema)
	if err != nil {
		return nil, err
	}

	err = file.Close()
	if err != nil {
		return nil, err
	}
	defer os.Remove(file.Name())

	schemaMap := make(map[string]string, 1)
	schemaMap[schemaFileName] = protobufSchema
	var schemaFilePaths []string
	schemaFilePaths = append(schemaFilePaths, schemaFileName)
	protobufParser := &protoparse.Parser{
		Accessor:              protoparse.FileContentsFromMap(schemaMap),
		ImportPaths:           []string{"."},
		InferImportPaths:      true,
		ValidateUnlinkedFiles: true,
		ErrorReporter:         errorReporter,
	}
	fds, err := protobufParser.ParseFiles(schemaFilePaths...)
	if err != nil {
		return nil, err
	}

	dynamicMessage := dynamic.NewMessage(fds[0].GetMessageTypes()[0])
	err = dynamicMessage.UnmarshalJSON([]byte(protobufMessage))
	if err != nil {
		return nil, err
	}

	bytes, err := dynamicMessage.Marshal()
	if err != nil {
		return nil, err
	}

	return bytes, nil
}

func TestNewConsumerIAMRequiresRegion(t *testing.T) {
	cc := conf.ConnectorConfig{
		Brokers: []string{"localhost:9092"},
		IAM:     conf.IAM{Enable: true},
	}
	_, err := NewConsumer(cc, time.Second)
	require.Error(t, err)
	require.Contains(t, err.Error(), "iam.region")
}

// A connector shutting down between Fetch and Commit closes a group consumer
// whose claim is still waiting for the commit. Close must not crash the
// process, and the uncommitted message must go to the next group member.
func TestGroupConsumerCloseWithUncommittedMessage(t *testing.T) {
	brokers := []string{"localhost:9092"}
	topic := nuid.Next()
	cc := conf.ConnectorConfig{Brokers: brokers, Topic: topic, GroupID: nuid.Next()}

	man, err := NewManager(cc, conf.DefaultBridgeConfig())
	require.NoError(t, err)
	require.NoError(t, man.CreateTopic(topic, 1, 1))
	man.Close()

	prod, err := NewProducer(cc, conf.DefaultBridgeConfig(), topic)
	require.NoError(t, err)
	defer prod.Close()

	fetch := func(c Consumer, timeout time.Duration) (Message, error) {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		return c.Fetch(ctx)
	}

	cons, err := NewConsumer(cc, 5*time.Second)
	require.NoError(t, err)

	// A new group starts at the newest offset, so keep producing until the
	// group has joined and a message comes through.
	var first Message
	for i := 0; ; i++ {
		require.Less(t, i, 30, "group never received a message")
		require.NoError(t, prod.Write(Message{Value: []byte("first")}))
		if first, err = fetch(cons, time.Second); err == nil {
			break
		}
	}
	require.NoError(t, cons.Commit(context.Background(), first))

	require.NoError(t, prod.Write(Message{Value: []byte("uncommitted")}))
	var pending Message
	for {
		pending, err = fetch(cons, 10*time.Second)
		require.NoError(t, err)
		if string(pending.Value) == "uncommitted" {
			break
		}
		require.NoError(t, cons.Commit(context.Background(), pending))
	}

	closed := make(chan error, 1)
	go func() { closed <- cons.Close() }()
	select {
	case err := <-closed:
		require.NoError(t, err)
	case <-time.After(30 * time.Second):
		t.Fatal("Close did not return")
	}

	next, err := NewConsumer(cc, 5*time.Second)
	require.NoError(t, err)
	defer next.Close()
	got, err := fetch(next, 30*time.Second)
	require.NoError(t, err)
	require.Equal(t, "uncommitted", string(got.Value))
}
