package main

import (
	"fmt"
	"os"
)

type Notificador interface {
	Enviar(destino, msg string) error
}

type Email struct{}

func (Email) Enviar(destino, msg string) error {
	fmt.Printf("[email] %s: %s\n", destino, msg)
	return nil
}

type SMS struct{}

func (SMS) Enviar(destino, msg string) error {
	fmt.Printf("[sms] %s: %s\n", destino, msg)
	return nil
}

type Slack struct{}

func (Slack) Enviar(destino, msg string) error {
	fmt.Printf("[slack] %s: %s\n", destino, msg)
	return nil
}

type Dispatcher struct {
	n Notificador
}

func (d Dispatcher) NotificarTodos(
	destinos []string, msg string) error {
	for _, dst := range destinos {
		if err := d.n.Enviar(dst, msg); err != nil {
			return err
		}
	}
	return nil
}

func novoNotificador(canal string) Notificador {
	switch canal {
	case "email":
		return Email{}
	case "sms":
		return SMS{}
	case "slack":
		return Slack{}
	default:
		// Uso como biblioteca: canal desconhecido
		// cai no e-mail. O CLI valida o canal antes.
		return Email{}
	}
}

func main() {
	if len(os.Args) < 4 {
		fmt.Println("uso: email|sms|slack|all DEST... MSG")
		return
	}
	canal := os.Args[1]
	switch canal {
	case "email", "sms", "slack", "all":
	default:
		fmt.Println("uso: email|sms|slack|all DEST... MSG")
		return
	}
	destinos := os.Args[2 : len(os.Args)-1]
	msg := os.Args[len(os.Args)-1]
	if canal == "all" {
		canais := []string{"email", "sms", "slack"}
		for _, c := range canais {
			d := Dispatcher{n: novoNotificador(c)}
			if err := d.NotificarTodos(destinos, msg); err != nil {
				fmt.Println("erro:", err)
				return
			}
		}
		return
	}
	d := Dispatcher{n: novoNotificador(canal)}
	if err := d.NotificarTodos(destinos, msg); err != nil {
		fmt.Println("erro:", err)
	}
}
