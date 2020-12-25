package types

type Message struct {
	Room string
	Time string
	Text string
}

func NewMessage(room, time, text string) Message {
	return Message{room, time, text}
}
