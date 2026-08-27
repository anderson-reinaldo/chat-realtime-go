package ui

import (
	"encoding/json"
	"fmt"
)

// Message é a struct compartilhada entre cliente e servidor via JSON.
type Message struct {
	SenderName  string
	MessageText string
}

// FromJsonString converte uma linha JSON recebida do socket em Message.
func FromJsonString(data string) (Message, error) {

	var message Message

	if len(data) <= 0 {
		return Message{}, fmt.Errorf("invalid data")
	}

	err := json.Unmarshal([]byte(data), &message)
	if err != nil {
		return Message{}, fmt.Errorf("invalid data")
	}

	return message, nil

}

// ToJsonString serializa a Message em JSON com \n para leitura por bufio.Scanner.
func (m Message) ToJsonString() string {
	data, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%s\n", string(data))
}
