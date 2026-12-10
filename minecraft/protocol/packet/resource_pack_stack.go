package packet

import (
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

const (
	EditorPackTypeNone       = 0x0
	EditorPackTypeCore       = 0x1
	EditorPackTypeAnnotation = 0x2
)

// ResourcePackStack is sent by the server to send the order in which resource packs and behaviour packs
// should be applied (and downloaded) by the client.
type ResourcePackStack struct {
	TexturePackRequired bool

	TexturePacks []protocol.StackResourcePack

	BaseGameVersion string

	Experiments []protocol.ExperimentData

	ExperimentsPreviouslyToggled bool
	// EditorPackTypes is a bitset of the built-in editor packs that the client should add to its resource
	// pack stack. It is a combination of the EditorPackType constants above.
	EditorPackTypes uint8
}

func (*ResourcePackStack) ID() uint32 {
	return IDResourcePackStack
}

func (pk *ResourcePackStack) Marshal(io protocol.IO) {
	io.Bool(&pk.TexturePackRequired)
	protocol.Slice(io, &pk.TexturePacks)
	io.String(&pk.BaseGameVersion)
	protocol.SliceUint32Length(io, &pk.Experiments)
	io.Bool(&pk.ExperimentsPreviouslyToggled)
	io.Uint8(&pk.EditorPackTypes)
}
