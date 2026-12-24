package content

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net/url"
	"strings"

	"github.com/eclipse/paho.golang/autopaho"
	"github.com/eclipse/paho.golang/paho"

	"github.com/databeast/cyberhud/display/feedkit"
)

// keepAliveSeconds is the MQTT keepalive the connection asks for.
const keepAliveSeconds = 30

// defaultReceiver is the package-level receiver that feeds msgBuffer.
var defaultReceiver = feedkit.NewReceiver("mqtt")

// startReceiver runs the receiver for policy. With no broker or no topic it
// stays idle and makes no connection attempts. A receiver that is already
// running is left alone.
func startReceiver(policy Policy, buf *feedkit.LineBuffer) {
	if strings.TrimSpace(policy.Broker) == "" || strings.TrimSpace(policy.Topic) == "" {
		return
	}
	defaultReceiver.Start(connect(policy, buf))
}

// connect returns the MQTT connection for policy: it connects to the broker,
// subscribes to the topic filter on every (re)connection and pushes every
// message into buf. The JSON field filter is read from the live policy per
// message, so changing it needs no reconnection. It returns when the context
// is cancelled.
//
// The client reconnects by itself, so an error here is only a configuration
// that cannot connect at all.
func connect(policy Policy, buf *feedkit.LineBuffer) feedkit.ConnectFunc {
	return func(ctx context.Context) error {
		broker, err := url.Parse(policy.Broker)
		if err != nil {
			return fmt.Errorf("invalid broker %q: %w", policy.Broker, err)
		}

		cfg := autopaho.ClientConfig{
			ServerUrls:                    []*url.URL{broker},
			TlsCfg:                        &tls.Config{MinVersion: tls.VersionTLS12},
			KeepAlive:                     keepAliveSeconds,
			CleanStartOnInitialConnection: true,
			ReconnectBackoff:              autopaho.NewConstantBackoff(feedkit.RetryDelay),
			ConnectUsername:               policy.Username,
			ConnectPassword:               []byte(policy.Password),
			OnConnectError: func(err error) {
				log.Printf("[cyberhudd] mqtt receiver: %v", err)
			},
			OnConnectionDown: func() bool {
				log.Printf("[cyberhudd] mqtt receiver: connection to %s lost, reconnecting", broker.Redacted())
				return true
			},
			ClientConfig: paho.ClientConfig{
				ClientID: policy.ClientID,
				OnPublishReceived: []func(paho.PublishReceived) (bool, error){
					func(pr paho.PublishReceived) (bool, error) {
						fields := feedkit.ParseFields(GetPolicy().JSONFields)
						feedkit.PushMessage(buf, string(pr.Packet.Payload), fields)
						return true, nil
					},
				},
				OnClientError: func(err error) {
					log.Printf("[cyberhudd] mqtt receiver: client error: %v", err)
				},
				OnServerDisconnect: func(d *paho.Disconnect) {
					log.Printf("[cyberhudd] mqtt receiver: broker disconnected us (reason %d)", d.ReasonCode)
				},
			},
		}
		cfg.OnConnectionUp = func(cm *autopaho.ConnectionManager, _ *paho.Connack) {
			// OnConnectionUp must not block, and a subscribe waits for the broker.
			go subscribe(ctx, cm, broker, policy)
		}

		cm, err := autopaho.NewConnection(ctx, cfg)
		if err != nil {
			return fmt.Errorf("connecting to %s: %w", broker.Redacted(), err)
		}
		<-cm.Done()
		return nil
	}
}

// subscribe subscribes the connection to the policy's topic filter. The
// session is clean, so it is repeated after every reconnection.
func subscribe(ctx context.Context, cm *autopaho.ConnectionManager, broker *url.URL, policy Policy) {
	suback, err := cm.Subscribe(ctx, &paho.Subscribe{
		Subscriptions: []paho.SubscribeOptions{{Topic: policy.Topic, QoS: byte(policy.QoS)}},
	})
	if err != nil {
		if ctx.Err() == nil {
			log.Printf("[cyberhudd] mqtt receiver: subscribe to %q failed: %v", policy.Topic, err)
		}
		return
	}
	for _, code := range suback.Reasons {
		if code >= 0x80 {
			log.Printf("[cyberhudd] mqtt receiver: broker refused subscription to %q (reason 0x%02x)", policy.Topic, code)
			return
		}
	}
	log.Printf("[cyberhudd] mqtt receiver: connected to %s, subscribed to %q (qos=%d)", broker.Redacted(), policy.Topic, policy.QoS)
}
