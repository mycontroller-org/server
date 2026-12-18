package utils

import (
	"testing"
	"time"
)

func TestResolveMqttClientTimeouts(t *testing.T) {
	tests := []struct {
		name                                          string
		keepAlive, pingTimeout, writeTimeout, connect string
		want                                          MqttClientTimeouts
	}{
		{
			name: "blank uses defaults",
			want: MqttClientTimeouts{
				KeepAlive:      60 * time.Second,
				PingTimeout:    20 * time.Second,
				WriteTimeout:   10 * time.Second,
				ConnectTimeout: 30 * time.Second,
			},
		},
		{
			name:         "unparseable uses defaults",
			keepAlive:    "nope",
			pingTimeout:  "nope",
			writeTimeout: "nope",
			connect:      "nope",
			want: MqttClientTimeouts{
				KeepAlive:      60 * time.Second,
				PingTimeout:    20 * time.Second,
				WriteTimeout:   10 * time.Second,
				ConnectTimeout: 30 * time.Second,
			},
		},
		{
			name:         "sub second keepalive becomes the default",
			keepAlive:    "500ms",
			pingTimeout:  "10s",
			writeTimeout: "5s",
			connect:      "15s",
			want: MqttClientTimeouts{
				KeepAlive:      60 * time.Second,
				PingTimeout:    10 * time.Second,
				WriteTimeout:   5 * time.Second,
				ConnectTimeout: 15 * time.Second,
			},
		},
		{
			name:         "fractional keepalive is whole seconds",
			keepAlive:    "1500ms",
			pingTimeout:  "10s",
			writeTimeout: "5s",
			connect:      "15s",
			want: MqttClientTimeouts{
				KeepAlive:      time.Second,
				PingTimeout:    500 * time.Millisecond,
				WriteTimeout:   5 * time.Second,
				ConnectTimeout: 15 * time.Second,
			},
		},
		{
			name:         "ping near half the keepalive leaves one poll of room",
			keepAlive:    "30s",
			pingTimeout:  "20s",
			writeTimeout: "10s",
			connect:      "30s",
			want: MqttClientTimeouts{
				KeepAlive:      30 * time.Second,
				PingTimeout:    10 * time.Second,
				WriteTimeout:   10 * time.Second,
				ConnectTimeout: 30 * time.Second,
			},
		},
		{
			name:         "ping on the poll margin is kept",
			keepAlive:    "30s",
			pingTimeout:  "10s",
			writeTimeout: "10s",
			connect:      "30s",
			want: MqttClientTimeouts{
				KeepAlive:      30 * time.Second,
				PingTimeout:    10 * time.Second,
				WriteTimeout:   10 * time.Second,
				ConnectTimeout: 30 * time.Second,
			},
		},
		{
			name:      "keepalive above the mqtt maximum is capped",
			keepAlive: "24h",
			want: MqttClientTimeouts{
				KeepAlive:      65535 * time.Second,
				PingTimeout:    20 * time.Second,
				WriteTimeout:   10 * time.Second,
				ConnectTimeout: 30 * time.Second,
			},
		},
		{
			name:      "keepalive that would wrap the uint16 field is capped",
			keepAlive: "65536s",
			want: MqttClientTimeouts{
				KeepAlive:      65535 * time.Second,
				PingTimeout:    20 * time.Second,
				WriteTimeout:   10 * time.Second,
				ConnectTimeout: 30 * time.Second,
			},
		},
		{
			name:         "keepalive at the mqtt maximum is kept",
			keepAlive:    "65535s",
			pingTimeout:  "20s",
			writeTimeout: "10s",
			connect:      "30s",
			want: MqttClientTimeouts{
				KeepAlive:      65535 * time.Second,
				PingTimeout:    20 * time.Second,
				WriteTimeout:   10 * time.Second,
				ConnectTimeout: 30 * time.Second,
			},
		},
		{
			name:         "ping equal to the poll margin is kept",
			keepAlive:    "60s",
			pingTimeout:  "25s",
			writeTimeout: "10s",
			connect:      "30s",
			want: MqttClientTimeouts{
				KeepAlive:      60 * time.Second,
				PingTimeout:    25 * time.Second,
				WriteTimeout:   10 * time.Second,
				ConnectTimeout: 30 * time.Second,
			},
		},
		{
			name:         "zero write and connect use the defaults",
			keepAlive:    "60s",
			pingTimeout:  "20s",
			writeTimeout: "0s",
			connect:      "0s",
			want: MqttClientTimeouts{
				KeepAlive:      60 * time.Second,
				PingTimeout:    20 * time.Second,
				WriteTimeout:   10 * time.Second,
				ConnectTimeout: 30 * time.Second,
			},
		},
		{
			name:         "safe custom values are kept",
			keepAlive:    "90s",
			pingTimeout:  "25s",
			writeTimeout: "8s",
			connect:      "45s",
			want: MqttClientTimeouts{
				KeepAlive:      90 * time.Second,
				PingTimeout:    25 * time.Second,
				WriteTimeout:   8 * time.Second,
				ConnectTimeout: 45 * time.Second,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := ResolveMqttClientTimeouts(test.keepAlive, test.pingTimeout, test.writeTimeout, test.connect)
			if got != test.want {
				t.Fatalf("ResolveMqttClientTimeouts() = %+v, want %+v", got, test.want)
			}
		})
	}
}
