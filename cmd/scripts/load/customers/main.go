package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/deividr/zion-api/cmd/scripts/load/loaddb"
	"github.com/schollz/progressbar/v3"
)

type Customer struct {
	Id        string    `json:"id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	Phone2    *string   `json:"phone2"`
	Email     *string   `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
	OldId     string    `json:"oldId"`
}

func main() {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		fmt.Println("Erro ao carregar fuso horário:", err)
		return
	}

	dbNewPool, dbOldPool, err := loaddb.Connect("")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer dbNewPool.Close()
	defer dbOldPool.Close()

	var totalCount int
	err = dbOldPool.QueryRow("SELECT COUNT(*) FROM cliente").Scan(&totalCount)
	if err != nil {
		fmt.Println("Erro ao contar registros:", err)
		return
	}

	fmt.Printf("Total de clientes a serem processados: %d\n", totalCount)

	results, err := dbOldPool.Query("SELECT cd_cliente, nm_cliente, nr_telefone1, nr_telefone2, ds_email, dt_criacao FROM cliente;")
	if err != nil {
		fmt.Println("Erro na query", err)
		return
	}

	var customers []Customer

	for results.Next() {
		var customer Customer
		var createdAtRaw []uint8

		err3 := results.Scan(
			&customer.OldId,
			&customer.Name,
			&customer.Phone,
			&customer.Phone2,
			&customer.Email,
			&createdAtRaw,
		)
		if err3 != nil {
			fmt.Println("Erro no scan do cliente:", err3)
			continue
		}

		createdAt, err := time.ParseInLocation("2006-01-02 15:04:05", string(createdAtRaw), loc)
		if err != nil {
			fmt.Printf("Data de criação inválida no cliente %s: %v\n", customer.OldId, err)
			continue
		}

		if customer.Phone2 != nil && strings.TrimSpace(*customer.Phone2) == "" {
			customer.Phone2 = nil
		}

		customer.CreatedAt = createdAt.UTC()
		customers = append(customers, customer)
	}

	results.Close()
	dbOldPool.Close()

	bar := progressbar.NewOptions(len(customers),
		progressbar.OptionSetDescription("Processando clientes"),
		progressbar.OptionSetWidth(50),
		progressbar.OptionShowCount(),
		progressbar.OptionShowIts(),
		progressbar.OptionSetPredictTime(true),
		progressbar.OptionFullWidth(),
		progressbar.OptionSetRenderBlankState(true),
	)

	var successCount int64
	var errorCount int64
	var wg sync.WaitGroup

	for _, customer := range customers {
		wg.Add(1)
		go func(customer Customer) {
			defer wg.Done()
			defer bar.Add(1)

			_, err := dbNewPool.Exec(context.Background(),
				`INSERT INTO customers (name, phone, phone2, email, old_id, created_at) 
				 VALUES ($1, $2, $3, $4, $5, $6)`,
				customer.Name,
				customer.Phone,
				customer.Phone2,
				customer.Email,
				customer.OldId,
				customer.CreatedAt,
			)

			if err != nil {
				fmt.Printf("Erro ao inserir cliente no PostgreSQL: %v\n", err)
				atomic.AddInt64(&errorCount, 1)
			} else {
				atomic.AddInt64(&successCount, 1)
			}
		}(customer)
	}

	wg.Wait()
	bar.Finish()

	fmt.Printf("\n\n=== ESTATÍSTICAS FINAIS ===\n")
	fmt.Printf("Total processados: %d\n", totalCount)
	fmt.Printf("Sucessos: %d\n", atomic.LoadInt64(&successCount))
	fmt.Printf("Erros: %d\n", atomic.LoadInt64(&errorCount))
	fmt.Printf("Taxa de sucesso: %.2f%%\n", float64(atomic.LoadInt64(&successCount))/float64(totalCount)*100)
}
