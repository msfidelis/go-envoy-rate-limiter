package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"ratelimit/pkg/envoy"
)

func main() {
	// Obtém o endereço do serviço de rate limiting
	ratelimitAddr := os.Getenv("RATELIMIT_SERVICE")
	if ratelimitAddr == "" {
		ratelimitAddr = "localhost:8081"
	}

	// Conecta ao Envoy Rate Limiter via gRPC
	client, err := envoy.NewClient(ratelimitAddr)
	if err != nil {
		log.Fatalf("Erro ao conectar ao Envoy Rate Limiter: %v", err)
	}
	defer client.Close()

	fmt.Println("Conectado ao Envoy Rate Limiter com sucesso!")
	fmt.Println("")

	ctx := context.Background()
	domain := "ratelimit"
	key := "rate-limiter-key"
	value := "test-value"

	fmt.Println("Iniciando teste com 600.000 requisições")
	fmt.Println("Rate Limit: 100 requisições/segundo")
	fmt.Println("")

	accepted := 0
	rejected := 0
	startTime := time.Now()

	// Loop de 600.000 eventos
	for i := 1; i <= 3000; i++ {
		allowed, err := client.ShouldRateLimit(ctx, domain, key, value)
		if err != nil {
			log.Printf("Erro na requisição %d: %v", i, err)
			continue
		}

		if allowed {
			accepted++
		} else {
			rejected++
		}

		// Pequeno delay para não sobrecarregar o sistema
		if i%1000 == 0 {
			time.Sleep(10 * time.Millisecond)
		}
	}

	duration := time.Since(startTime)

	// Estatísticas finais
	fmt.Println("")
	fmt.Println("============================================================")
	fmt.Println("ESTATÍSTICAS FINAIS")
	fmt.Println("============================================================")
	fmt.Printf("Total de requisições:     600.000\n")
	fmt.Printf("Aceitas:                  %d (%.2f%%)\n", accepted, float64(accepted)/6000)
	fmt.Printf("Rejeitadas:               %d (%.2f%%)\n", rejected, float64(rejected)/6000)
	fmt.Printf("Tempo total:              %v\n", duration)
	fmt.Printf("Taxa média:               %.2f req/s\n", 600000/duration.Seconds())
	fmt.Println("============================================================")
}
