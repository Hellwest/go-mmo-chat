package types

const ProtocolIdSize int = 8
const CommandIdSize int = 4
const PacketIdSize int = 2
const CrcSize int = 4

type udpPacket struct {
	ProtocolId [ProtocolIdSize]byte
	CommandId  [CommandIdSize]byte
	PacketId   [PacketIdSize]byte
	Body       []byte
	Crc        [CrcSize]byte
}

func NewUDPPacket(protocolId [ProtocolIdSize]byte, commandId [CommandIdSize]byte, packetId [PacketIdSize]byte, body []byte, crc [CrcSize]byte) udpPacket {
	return udpPacket{protocolId, commandId, packetId, body, crc}
}
