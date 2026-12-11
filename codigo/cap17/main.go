package main

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

func verificar(
	ctx context.Context, url string,
	results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	req, err := http.NewRequestWithContext(
		ctx, "HEAD", url, nil)
	if err != nil {
		results <- fmt.Sprintf("%s: erro ao criar requisicao: %v",
			url, err)
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			results <- fmt.Sprintf("%s: cancelado (%v)",
				url, ctx.Err())
		} else {
			results <- fmt.Sprintf("%s: erro: %v", url, err)
		}
		return
	}
	defer resp.Body.Close()

	results <- fmt.Sprintf("%s: status %d",
		url, resp.StatusCode)
}

func main() {
	urls := []string{
		"https://go.dev",
		"https://pkg.go.dev",
		"https://example.com",
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second)
	defer cancel()

	results := make(chan string, len(urls))
	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Add(1)
		go verificar(ctx, url, results, &wg)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		fmt.Println(r)
	}

	if ctx.Err() == context.DeadlineExceeded {
		fmt.Println("aviso: tempo limite atingido")
	}
}
