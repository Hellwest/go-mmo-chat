package inputs

type GetMessagesFilter struct {
	Room string
}

type SendMessageInput struct {
	Room string `json:"Room"`
	Text string `json:"Text"`
}

func NewGetMessagesFilter(room string) GetMessagesFilter {
	return GetMessagesFilter{room}
}

func NewSendMessageInput(room, text string) SendMessageInput {
	return SendMessageInput{room, text}
}
