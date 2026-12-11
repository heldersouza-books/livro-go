package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// LogEntry representa uma linha de log estruturada.
type LogEntry struct {
	IP         string
	Method     string
	Path       string
	StatusCode int
	Bytes      int
}

// ParseLogLine faz o parsing de uma linha de log.
// Exemplo: "192.168.1.10 - /api/users 200 1024"
// Neste formato simplificado não há método: o campo
// do meio é o placeholder "-" e Method fica com "-".
func ParseLogLine(line string) (LogEntry, error) {
	fields := strings.Fields(line)
	if len(fields) < 5 {
		return LogEntry{}, fmt.Errorf(
			"linha de log inválida: %s", line)
	}

	statusCode, err := strconv.Atoi(fields[3])
	if err != nil {
		return LogEntry{}, fmt.Errorf(
			"status code inválido (%s): %w", fields[3], err)
	}

	bytes, err := strconv.Atoi(fields[4])
	if err != nil {
		return LogEntry{}, fmt.Errorf(
			"tamanho de bytes inválido (%s): %w", fields[4], err)
	}

	return LogEntry{
		IP:         fields[0],
		Method:     fields[1],
		Path:       fields[2],
		StatusCode: statusCode,
		Bytes:      bytes,
	}, nil
}

func main() {
	fmt.Println("=== Analisador de Logs HTTP " +
		"(LogAnalyzer) ===")
	fmt.Println()

	// 1. Array de limiares de alerta fixo
	// Arrays em Go possuem tamanho fixo na compilação.
	alertThresholds := [3]int{400, 500, 503}
	fmt.Printf("Limiares de Alerta Configurados "+
		"(Array): %v\n\n", alertThresholds)

	// 2. Fila bruta de logs simulados (Slices)
	rawLogs := []string{
		"192.168.1.10 - /api/users 200 1024",
		"10.0.0.5 - /login 401 256",
		"192.168.1.10 - /api/users 200 1024",
		"172.16.0.42 - /checkout 500 4096",
		"10.0.0.5 - /dashboard 200 2048",
		"192.168.1.15 - /api/products 404 128",
		"172.16.0.42 - /checkout 500 4096",
		"192.168.1.10 - /api/users 200 1024",
		"10.0.0.5 - /admin 403 64",
		"192.168.1.20 - /health 200 32",
		"172.16.0.42 - /api/orders 502 1024",
		"192.168.1.15 - /missing 404 128",
	}

	// 3. Processamento: strings brutas viram LogEntry
	var entries []LogEntry
	for _, raw := range rawLogs {
		entry, err := ParseLogLine(raw)
		if err != nil {
			fmt.Printf("Aviso: %v\n", err)
			continue
		}
		entries = append(entries, entry)
	}

	fmt.Printf("Total de logs processados com sucesso: %d\n\n",
		len(entries))

	// 4. Mapas para agregação (status, IP, rota)
	statusCounts := make(map[int]int)
	ipCounts := make(map[string]int)
	pathErrors := make(map[string]int)

	for _, entry := range entries {
		// Contagem por Status HTTP
		statusCounts[entry.StatusCode]++

		// Contagem por IP
		ipCounts[entry.IP]++

		// Se for erro (>= 400), registrar por rota
		if entry.StatusCode >= 400 {
			pathErrors[entry.Path]++
		}
	}

	// 5. Relatórios com maps e slices ordenados
	fmt.Println("--- Relatório: Contagem por Status HTTP ---")
	// Extraindo as chaves do map para ordenação em slice
	var statuses []int
	for status := range statusCounts {
		statuses = append(statuses, status)
	}
	sort.Ints(statuses)

	for _, status := range statuses {
		count := statusCounts[status]
		category := "Sucesso/Redirecionamento"
		if status >= 400 && status < 500 {
			category = "Erro do Cliente (Client Error)"
		} else if status >= 500 {
			category = "Erro do Servidor (Server Error)"
		}
		fmt.Printf("  HTTP %d (%s): %d requisições\n",
			status, category, count)
	}
	fmt.Println()

	fmt.Println("--- Relatório: Top IPs de Origem ---")
	type ipStat struct {
		ip    string
		count int
	}
	var ipStats []ipStat
	for ip, count := range ipCounts {
		ipStats = append(ipStats, ipStat{ip: ip, count: count})
	}
	// Ordenar IPs por contagem decrescente
	sort.Slice(ipStats, func(i, j int) bool {
		if ipStats[i].count != ipStats[j].count {
			return ipStats[i].count > ipStats[j].count
		}
		return ipStats[i].ip < ipStats[j].ip
	})

	for _, stat := range ipStats {
		fmt.Printf("  IP: %-15s | Requisições: %d\n",
			stat.ip, stat.count)
	}
	fmt.Println()

	fmt.Println("--- Relatório: Rotas com Mais Erros " +
		"(>= 400) ---")
	if len(pathErrors) == 0 {
		fmt.Println("  Nenhum erro registrado.")
	} else {
		type routeStat struct {
			path  string
			count int
		}
		var routeStats []routeStat
		for path, count := range pathErrors {
			routeStats = append(routeStats,
				routeStat{path: path, count: count})
		}
		sort.Slice(routeStats, func(i, j int) bool {
			if routeStats[i].count != routeStats[j].count {
				return routeStats[i].count > routeStats[j].count
			}
			return routeStats[i].path < routeStats[j].path
		})
		for _, stat := range routeStats {
			fmt.Printf("  Rota: %-20s | Erros: %d\n",
				stat.path, stat.count)
		}
	}

	fmt.Println()
	fmt.Println("Análise de logs concluída com sucesso.")
}
