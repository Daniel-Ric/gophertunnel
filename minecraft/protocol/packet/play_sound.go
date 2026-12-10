package packet

import (
	"github.com/go-gl/mathgl/mgl32"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

type PlaySound struct {
	SoundName string

	Position mgl32.Vec3

	Volume float32

	Pitch float32

	LoopCount int32

	BypassListenerRangeCheck bool

	Handle protocol.Optional[uint64]

	PlaybackPositionSeconds protocol.Optional[float32]
	// StartDelaySeconds is an optional delay, in seconds, before the playback timeline starts. If not set,
	// playback starts when the audio is ready. If set, the timeline starts after the delay and audio that
	// loads later seeks forward to catch up.
	StartDelaySeconds protocol.Optional[float32]
	// AttachOptions optionally specifies an entity to attach the sound to so its position follows the entity.
	AttachOptions protocol.Optional[protocol.SoundAttachOptions]
}

func (*PlaySound) ID() uint32 {
	return IDPlaySound
}

func (pk *PlaySound) Marshal(io protocol.IO) {
	io.String(&pk.SoundName)
	io.SoundPos(&pk.Position)
	io.Float32(&pk.Volume)
	io.Float32(&pk.Pitch)
	io.Varint32(&pk.LoopCount)
	io.Bool(&pk.BypassListenerRangeCheck)
	protocol.OptionalFunc(io, &pk.Handle, io.Uint64)
	protocol.OptionalFunc(io, &pk.PlaybackPositionSeconds, io.Float32)
	protocol.OptionalFunc(io, &pk.StartDelaySeconds, io.Float32)
	protocol.OptionalMarshaler(io, &pk.AttachOptions)
}
