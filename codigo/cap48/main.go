package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"
)

// envOu devolve a variavel de ambiente ou o padrao.
func envOu(nome, padrao string) string {
	if valor := os.Getenv(nome); valor != "" {
		return valor
	}
	return padrao
}

func main() {
	porta := envOu("PORT", "8443")
	caCert := envOu("CA_CERT", "ca.crt")
	servCert := envOu("SERVER_CERT", "server.crt")
	servKey := envOu("SERVER_KEY", "server.key")
	cliCert := envOu("CLIENT_CERT", "client.crt")
	cliKey := envOu("CLIENT_KEY", "client.key")

	servidor := &ServidorSeguro{}

	go func() {
		err := servidor.Iniciar(":"+porta,
			servCert, servKey, caCert)
		if err != nil {
			log.Fatal("erro ao iniciar servidor seguro", err)
		}
	}()

	cliente := &ClienteSeguro{}

	// Tenta ate o servidor aceitar a requisicao:
	// o Sleep fixo perdia a corrida na subida.
	var resultado []byte
	var err error
	for tentativa := 1; tentativa <= 10; tentativa++ {
		resultado, err = cliente.Requisicao(
			"https://localhost:"+porta+"/",
			cliCert, cliKey, caCert)
		if err == nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if err != nil {
		slog.Error("erro na requisição mTLS", "erro", err)
		return
	}

	fmt.Printf("resposta do servidor seguro: %s\n",
		string(resultado))
}
