package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
)

// ChatGroup mantém todas as conexões ativas para retransmitir mensagens.
type ChatGroup struct {
	Connections []net.Conn
}

func main() {

	// Abre um socket TCP na porta 8080 e fica aguardando conexões.
	listener, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Erro ao subir o servidor")
		return
	}

	defer listener.Close()

	chatGroup := &ChatGroup{
		Connections: []net.Conn{},
	}

	fmt.Println("Servidor rodando na 8080")
	// Loop infinito: cada nova conexão é tratada em uma goroutine separada.
	for {
		connection, err := listener.Accept()
		if err != nil {
			fmt.Println("erro ao aceitar conexao")
			return
		}

		chatGroup.Connections = append(chatGroup.Connections, connection)
		go handleConnection(connection, chatGroup)
	}
}

// handleConnection lê mensagens de um cliente e as envia para os demais.
func handleConnection(connection net.Conn, chat *ChatGroup) {
	defer connection.Close()

	fmt.Println("Novo cliente conectado")

	// Lê linha a linha — cada mensagem JSON vem terminada com \n.
	scanner := bufio.NewScanner(connection)

	for scanner.Scan() {
		clientMsg := scanner.Text()
		fmt.Println("Mensagem recebida:" + clientMsg)

		message, err := FromJsonString(clientMsg)
		if err != nil {
			return
		}

		fmt.Printf("Mensagem recebida do user: [%s] - Mensagem [%s]\n", message.SenderName, message.MessageText)

		// Broadcast: envia a mensagem para todos, exceto quem enviou.
		for _, userConn := range chat.Connections {

			if userConn == connection {
				continue
			}

			fmt.Printf("Messagem [%s] - enviada para [%s]\n", message.MessageText, userConn.RemoteAddr())

			_, err = userConn.Write([]byte(message.ToJsonString()))
			if err != nil {
				fmt.Println("Erro ao enviar mensagem ao client")
				break
			}
		}

	}
}

// Message representa o payload trocado entre cliente e servidor.
type Message struct {
	SenderName  string
	MessageText string
}

// FromJsonString desserializa uma linha JSON recebida pela conexão TCP.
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

// ToJsonString serializa a mensagem em JSON com \n no final para o Scanner.
func (m Message) ToJsonString() string {
	data, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%s\n", string(data))
}
