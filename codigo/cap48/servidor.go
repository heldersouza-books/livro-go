package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log/slog"
	"net/http"
	"os"
)

type ServidorSeguro struct{}

func (s *ServidorSeguro) Manipulador(
	w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintln(w,
		`{"status":"ok","mensagem":"acesso via mTLS"}`)
}

func (s *ServidorSeguro) Iniciar(endereco string,
	certFile, keyFile, caFile string) error {
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return fmt.Errorf("erro ao carregar "+
			"certificado do servidor: %w", err)
	}

	caCert, err := os.ReadFile(caFile)
	if err != nil {
		return fmt.Errorf("erro ao carregar CA: %w", err)
	}
	caPool := x509.NewCertPool()
	if !caPool.AppendCertsFromPEM(caCert) {
		return fmt.Errorf("CA invalida: %s", caFile)
	}

	config := &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    caPool,
	}

	servidor := &http.Server{
		Addr:      endereco,
		TLSConfig: config,
		Handler:   http.HandlerFunc(s.Manipulador),
	}

	slog.Info("servidor seguro iniciado", "endereco", endereco)
	return servidor.ListenAndServeTLS("", "")
}
