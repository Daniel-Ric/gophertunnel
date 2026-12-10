package packet

import (
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

type Transfer struct {
	Address string

	Port uint16

	ReloadWorld bool

	GatheringJoinInfo protocol.Optional[protocol.GatheringJoinInfo]
	// UIOptions optionally customises the loading screen shown while transferring to the destination server.
	// It does not apply to world reloads.
	UIOptions protocol.Optional[protocol.TransferUIOptions]
}

func (*Transfer) ID() uint32 {
	return IDTransfer
}

func (pk *Transfer) Marshal(io protocol.IO) {
	io.String(&pk.Address)
	io.Uint16(&pk.Port)
	io.Bool(&pk.ReloadWorld)
	protocol.OptionalMarshaler(io, &pk.GatheringJoinInfo)
	protocol.OptionalMarshaler(io, &pk.UIOptions)
}
