package main

import (
	"bufio"
	"client/ui"
	"fmt"
	"net"
	"os"

	tea "charm.land/bubbletea/v2"
)

func main() {

	// Estabelece conexão TCP com o servidor na porta 8080.
	serverConnection, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Erro ao se conectar ao servidor")
		return
	}

	defer serverConnection.Close()

	fmt.Println("Escreva o seu nome para entrar no chat")
	var user string
	userNameInput := bufio.NewScanner(os.Stdin)
	if userNameInput.Scan() {
		user = userNameInput.Text()
	}

	model := ui.InitModel(serverConnection, user)
	p := tea.NewProgram(model)

	// Goroutine que escuta mensagens do servidor em paralelo à interface.
	go func() {
		serverScanner := bufio.NewScanner(serverConnection)
		for serverScanner.Scan() {
			text := serverScanner.Text()
			message, _ := ui.FromJsonString(text)

			// Envia a mensagem recebida para o loop de eventos da UI.
			p.Send(message)

		}
	}()

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Oof: %v\n", err)
	}

}
