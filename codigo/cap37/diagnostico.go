package main

import (
	"fmt"
	"sync"
)

var muA, muB sync.Mutex

func leakGoroutine() {
	ch := make(chan int)
	go func() {
		<-ch // bloqueia para sempre
	}()
	fmt.Println("goroutine leak iniciada " +
		"(aguardando canal nunca fechado)")
}

func causarDeadlock() {
	go func() {
		muA.Lock()
		fmt.Println("goroutine 1: segurando A, esperando B")
		muB.Lock()
		muB.Unlock()
		muA.Unlock()
	}()
	go func() {
		muB.Lock()
		fmt.Println("goroutine 2: segurando B, esperando A")
		muA.Lock()
		muA.Unlock()
		muB.Unlock()
	}()
	fmt.Println("deadlock iniciado (aguarde a detecao do Go)")
}

func causarRace() {
	var contador int
	go func() { contador++ }()
	go func() { contador++ }()
	fmt.Println("race condition iniciada " +
		"(detectada por -race)")
}
