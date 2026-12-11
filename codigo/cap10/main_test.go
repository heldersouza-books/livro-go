package main

import (
	"errors"
	"testing"
)

// fakeNotificador registra as chamadas para teste.
type fakeNotificador struct {
	destinos  []string
	mensagens []string
	err       error
}

func (f *fakeNotificador) Enviar(
	destino, msg string) error {
	f.destinos = append(f.destinos, destino)
	f.mensagens = append(f.mensagens, msg)
	return f.err
}

func TestDispatcherNotificaTodos(t *testing.T) {
	fake := &fakeNotificador{}
	d := Dispatcher{n: fake}
	err := d.NotificarTodos(
		[]string{"a@b.com", "c@d.com"}, "ola")
	if err != nil {
		t.Fatalf("NotificarTodos() = %v; want nil", err)
	}
	if len(fake.destinos) != 2 {
		t.Fatalf("destinos = %v; want 2", fake.destinos)
	}
	if fake.destinos[0] != "a@b.com" ||
		fake.destinos[1] != "c@d.com" {
		t.Errorf("destinos = %v", fake.destinos)
	}
}

func TestDispatcherPropagaErro(t *testing.T) {
	fake := &fakeNotificador{err: errors.New("falha")}
	d := Dispatcher{n: fake}
	err := d.NotificarTodos([]string{"a@b.com"}, "ola")
	if err == nil {
		t.Fatal("NotificarTodos() = nil; want erro")
	}
}

func TestNovoNotificador(t *testing.T) {
	if _, ok := novoNotificador("email").(Email); !ok {
		t.Error("novoNotificador(email) não é Email")
	}
	if _, ok := novoNotificador("sms").(SMS); !ok {
		t.Error("novoNotificador(sms) não é SMS")
	}
	if _, ok := novoNotificador("slack").(Slack); !ok {
		t.Error("novoNotificador(slack) não é Slack")
	}
	// Canal desconhecido cai no e-mail (o CLI valida
	// o canal antes; aqui só documentamos o default).
	if _, ok := novoNotificador("xyz").(Email); !ok {
		t.Error("novoNotificador(xyz) não é Email")
	}
}
