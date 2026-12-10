package packet

import (
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

const (
	CompressionAlgorithmFlate = iota
	CompressionAlgorithmSnappy
	CompressionAlgorithmNone = 0xffff
)

const (
	SCTPRecoveryProfileDefault = iota
	SCTPRecoveryProfileFast
	SCTPRecoveryProfileBalanced
)

// NetworkSettings is sent by the server to update a variety of network settings. These settings modify the
// way packets are sent over the network stack.
type NetworkSettings struct {
	CompressionThreshold uint16

	CompressionAlgorithm uint16

	ClientThrottle bool

	ClientThrottleThreshold uint8

	ClientThrottleScalar float32
	// SCTPRecoveryProfile specifies which recovery profile is used when retrying lost data. It is one of the
	// SCTPRecoveryProfile constants above.
	SCTPRecoveryProfile uint8
}

func (*NetworkSettings) ID() uint32 {
	return IDNetworkSettings
}

func (pk *NetworkSettings) Marshal(io protocol.IO) {
	io.Uint16(&pk.CompressionThreshold)
	io.Uint16(&pk.CompressionAlgorithm)
	io.Bool(&pk.ClientThrottle)
	io.Uint8(&pk.ClientThrottleThreshold)
	io.Float32(&pk.ClientThrottleScalar)
	io.Uint8(&pk.SCTPRecoveryProfile)
}
