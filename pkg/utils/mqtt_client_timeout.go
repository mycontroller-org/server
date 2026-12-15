package utils

import "time"

const (
	// MqttKeepAliveDefault is long enough that a slow path does not look like a dead broker.
	// The broker closes the socket at 1.5 times this value.
	MqttKeepAliveDefault = 60 * time.Second
	// MqttPingTimeoutDefault is how long the client waits for a ping reply.
	// It stays under half the default keepalive, so the client notices before the broker.
	MqttPingTimeoutDefault = 20 * time.Second
	// MqttWriteTimeoutDefault stops a stuck publish from holding the socket with no deadline.
	MqttWriteTimeoutDefault = 10 * time.Second
	// MqttConnectTimeoutDefault is how long the first connection attempt may take.
	MqttConnectTimeoutDefault = 30 * time.Second
)

// MqttClientTimeouts are the durations passed to the MQTT client.
type MqttClientTimeouts struct {
	KeepAlive      time.Duration
	PingTimeout    time.Duration
	WriteTimeout   time.Duration
	ConnectTimeout time.Duration
}

// ResolveMqttClientTimeouts turns MQTT client timeout strings into durations.
// Blank or unparseable values use the defaults. Keepalive is whole seconds and at least one
// second, because the client stores it in seconds and zero is rejected by the broker.
// Ping timeout must be greater than zero and shorter than half the keepalive, so the client
// gives up before the broker closes the socket. A write or connect timeout of zero is replaced
// with the default, because zero turns the write deadline off.
func ResolveMqttClientTimeouts(keepAlive, pingTimeout, writeTimeout, connectTimeout string) MqttClientTimeouts {
	resolvedKeepAlive := ToDuration(keepAlive, MqttKeepAliveDefault).Truncate(time.Second)
	if resolvedKeepAlive < time.Second {
		resolvedKeepAlive = MqttKeepAliveDefault
	}

	halfKeepAlive := resolvedKeepAlive / 2
	resolvedPing := ToDuration(pingTimeout, MqttPingTimeoutDefault)
	if resolvedPing <= 0 || resolvedPing >= halfKeepAlive {
		resolvedPing = MqttPingTimeoutDefault
		if resolvedPing >= halfKeepAlive {
			resolvedPing = halfKeepAlive
		}
	}

	resolvedWrite := ToDuration(writeTimeout, MqttWriteTimeoutDefault)
	if resolvedWrite <= 0 {
		resolvedWrite = MqttWriteTimeoutDefault
	}

	resolvedConnect := ToDuration(connectTimeout, MqttConnectTimeoutDefault)
	if resolvedConnect <= 0 {
		resolvedConnect = MqttConnectTimeoutDefault
	}

	return MqttClientTimeouts{
		KeepAlive:      resolvedKeepAlive,
		PingTimeout:    resolvedPing,
		WriteTimeout:   resolvedWrite,
		ConnectTimeout: resolvedConnect,
	}
}
