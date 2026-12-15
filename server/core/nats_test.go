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
 *
 */

package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nats-io/jwt/v2"
	"github.com/nats-io/nats-kafka/server/conf"
	gnatsserver "github.com/nats-io/nats-server/v2/server"
	gnatsd "github.com/nats-io/nats-server/v2/test"
	"github.com/nats-io/nkeys"
	"github.com/stretchr/testify/require"
)

func TestConnectToNATSWithBearerJWT(t *testing.T) {
	okp, err := nkeys.CreateOperator()
	require.NoError(t, err)
	opub, err := okp.PublicKey()
	require.NoError(t, err)

	akp, err := nkeys.CreateAccount()
	require.NoError(t, err)
	apub, err := akp.PublicKey()
	require.NoError(t, err)
	ajwt, err := jwt.NewAccountClaims(apub).Encode(okp)
	require.NoError(t, err)

	resolver := &gnatsserver.MemAccResolver{}
	require.NoError(t, resolver.Store(apub, ajwt))

	opts := gnatsd.DefaultTestOptions
	opts.Port = -1
	opts.TrustedKeys = []string{opub}
	opts.AccountResolver = resolver
	s := gnatsd.RunServer(&opts)
	defer s.Shutdown()

	userJWT := func(bearer bool) string {
		ukp, err := nkeys.CreateUser()
		require.NoError(t, err)
		upub, err := ukp.PublicKey()
		require.NoError(t, err)
		uc := jwt.NewUserClaims(upub)
		uc.BearerToken = bearer
		ujwt, err := uc.Encode(akp)
		require.NoError(t, err)
		return ujwt
	}

	connect := func(token string) error {
		path := filepath.Join(t.TempDir(), "user.jwt")
		require.NoError(t, os.WriteFile(path, []byte(token+"\n"), 0600))

		bridge := NewNATSKafkaBridge()
		bridge.running = true
		bridge.config.NATS = conf.NATSConfig{
			Servers:        []string{s.ClientURL()},
			ConnectTimeout: 2000,
			UserBearerJWT:  path,
		}
		err := bridge.connectToNATS()
		if bridge.nats != nil {
			bridge.nats.Close()
		}
		return err
	}

	// The bridge holds no seed, so it can only authenticate with a JWT the
	// account marked as bearer; anything else must be rejected by the server.
	require.NoError(t, connect(userJWT(true)))
	require.Error(t, connect(userJWT(false)))
}
