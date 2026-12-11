package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
)

const versao = "1.0.0"

func main() {
	if len(os.Args) < 2 {
		imprimirUso()
		os.Exit(1)
	}
	switch os.Args[1] {
	case "version":
		runVersion()
	case "status":
		runStatus(os.Args[2:])
	case "echo":
		runEcho(os.Args[2:])
	case "operacao":
		runOperacao(os.Args[2:])
	case "ajuda", "-h", "--help":
		imprimirUso()
	default:
		fmt.Printf("subcomando desconhecido: %s\n\n", os.Args[1])
		imprimirUso()
		os.Exit(1)
	}
}

func imprimirUso() {
	fmt.Printf("Ops - ferramenta de operacoes v%s\n\n", versao)
	fmt.Println("Uso: ops <subcomando> [argumentos]")
	fmt.Println()
	fmt.Println("Subcomandos:")
	fmt.Println("  version     Mostra a versao da ferramenta")
	fmt.Println("  status      Mostra informacoes do ambiente")
	fmt.Println("  echo <texto> Imprime o texto informado")
	fmt.Println("  operacao <a> <b> <op>  Calcula (+, -, *)")
	fmt.Println()
	fmt.Println("Use 'ops <subcomando> -h' para ajuda.")
}

func runVersion() {
	fmt.Printf("ops v%s\n", versao)
}

func runStatus(args []string) {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	detalhado := fs.Bool("detalhado", false,
		"mostra mais informacoes")
	fs.Parse(args)
	fmt.Printf("SO: %s\n", runtime.GOOS)
	fmt.Printf("Arquitetura: %s\n", runtime.GOARCH)
	fmt.Printf("Versao Go: %s\n", runtime.Version())
	if *detalhado {
		fmt.Printf("CPUs: %d\n", runtime.NumCPU())
	}
}

func runEcho(args []string) {
	fs := flag.NewFlagSet("echo", flag.ExitOnError)
	repetir := fs.Int("n", 1, "numero de vezes para repetir")
	fs.Parse(args)
	texto := strings.Join(fs.Args(), " ")
	for i := 0; i < *repetir; i++ {
		fmt.Println(texto)
	}
}

func runOperacao(args []string) {
	fs := flag.NewFlagSet("operacao", flag.ExitOnError)
	fs.Parse(args)
	if fs.NArg() < 3 {
		fmt.Println("uso: operacao <a> <b> <op>")
		os.Exit(1)
	}
	a, err1 := strconv.ParseFloat(fs.Arg(0), 64)
	b, err2 := strconv.ParseFloat(fs.Arg(1), 64)
	op := fs.Arg(2)
	if err1 != nil || err2 != nil {
		fmt.Println("a e b devem ser numeros")
		os.Exit(1)
	}
	resultado, err := calcular(a, b, op)
	if err != nil {
		fmt.Printf("operacao desconhecida: %s\n", op)
		os.Exit(1)
	}
	fmt.Printf("resultado: %g\n", resultado)
}

func calcular(a, b float64, op string) (float64, error) {
	switch op {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	default:
		return 0, fmt.Errorf("operacao desconhecida: %s", op)
	}
}
