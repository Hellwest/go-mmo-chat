package types

const ProtocolIdSize = 8
const CommandIdSize = 4
const PacketIdSize = 2
const CrcSize = 4

type Message struct {
	Room string
	Time string
	Text string
}

type UDPPacket struct {
	ProtocolId [ProtocolIdSize]byte
	CommandId  [CommandIdSize]byte
	PacketId   [PacketIdSize]byte
	Body       []byte
	Crc        [CrcSize]byte
}
