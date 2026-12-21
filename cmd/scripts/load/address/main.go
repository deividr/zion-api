package main

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/deividr/zion-api/internal/domain"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/schollz/progressbar/v3"
)

func convertDistanceToInt8(distanceStr string) (int, error) {
	cleanStr := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(distanceStr), ",", "."))
	divisor := 1.0
	switch {
	case strings.HasSuffix(cleanStr, "km"):
		cleanStr = strings.TrimSuffix(cleanStr, "km")
	case strings.HasSuffix(cleanStr, "m"):
		cleanStr = strings.TrimSuffix(cleanStr, "m")
		divisor = 1000
	}

	distance, err := strconv.ParseFloat(strings.TrimSpace(cleanStr), 64)
	if err != nil {
		return 0, fmt.Errorf("error ao converter distância: %v", err)
	}

	return int(math.Ceil(distance / divisor)), nil
}

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Printf("erro ao carregar .env: %v", err)
		return
	}

	dbNewPool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL_LOAD"))
	if err != nil {
		fmt.Println("Erro ao conectar no PostgreSQL:", err)
		return
	}
	defer dbNewPool.Close()

	user := os.Getenv("MYSQL_USER")
	password := os.Getenv("MYSQL_PASSWORD")
	host := os.Getenv("MYSQL_HOST")
	port := os.Getenv("MYSQL_PORT")
	dbname := os.Getenv("MYSQL_DATABASE")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", user, password, host, port, dbname)
	dbOldPool, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println("Erro na conexão com o banco MySql", err)
		return
	}
	defer dbOldPool.Close()

	results, err2 := dbOldPool.Query(`
		SELECT e.cd_endereco, e.cd_cliente, IFNULL(e.cd_cep, ''), e.ds_logradouro, IFNULL(e.nr_logradouro, ''),
		       IFNULL(e.ds_bairro, ''), IFNULL(e.ds_cidade, ''), IFNULL(e.ds_uf, ''), IFNULL(e.ds_complemento, ''), e.ds_distancia,
		       e.cd_endereco = (SELECT MAX(e2.cd_endereco) FROM endereco e2 WHERE e2.cd_cliente = e.cd_cliente AND TRIM(e2.ds_logradouro) != '') AS is_default
		  FROM endereco e
		 WHERE TRIM(e.ds_logradouro) != '';`)
	if err2 != nil {
		fmt.Println("Erro na query", err2)
		return
	}

	type AddressWithCustomer struct {
		Address       domain.Address
		OldCustomerId *string
		IsDefault     bool
	}

	var oldAddresses []AddressWithCustomer

	for results.Next() {
		var address domain.Address
		var oldCustomerId *string
		var distanceStr *string
		var isDefault bool

		err := results.Scan(
			&address.OldId,
			&oldCustomerId,
			&address.Cep,
			&address.Street,
			&address.Number,
			&address.Neighborhood,
			&address.City,
			&address.State,
			&address.AditionalDetails,
			&distanceStr,
			&isDefault,
		)
		if err != nil {
			fmt.Println("Erro no scan do endereço:", err)
			continue
		}

		if distanceStr != nil {
			result, err := convertDistanceToInt8(*distanceStr)
			if err != nil {
				fmt.Printf("Distância inválida no endereço %s, usando 0: %v\n", *address.OldId, err)
				result = 0
			}
			address.Distance = &result
		} else {
			zero := 0
			address.Distance = &zero
		}

		oldAddresses = append(oldAddresses, AddressWithCustomer{
			Address:       address,
			OldCustomerId: oldCustomerId,
			IsDefault:     isDefault,
		})
	}

	results.Close()
	dbOldPool.Close()

	bar := progressbar.NewOptions(len(oldAddresses),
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
	wg := sync.WaitGroup{}

	processAddress := func(addrWithCustomer AddressWithCustomer) {
		address := addrWithCustomer.Address
		oldCustomerId := addrWithCustomer.OldCustomerId

		// Inserir o endereço e obter o ID gerado
		var addressId string
		err := dbNewPool.QueryRow(context.Background(),
			`INSERT INTO addresses (old_id, cep, street, number, neighborhood, city, state, aditional_details, distance)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			 RETURNING id`,
			address.OldId,
			address.Cep,
			address.Street,
			address.Number,
			address.Neighborhood,
			address.City,
			address.State,
			address.AditionalDetails,
			address.Distance,
		).Scan(&addressId)
		if err != nil {
			fmt.Println("Erro ao inserir endereço no PostgreSQL: ", err)
			atomic.AddInt64(&errorCount, 1)
			return
		}

		// Se tiver customer_id, criar o relacionamento
		if oldCustomerId != nil {
			var customerId string
			err := dbNewPool.QueryRow(context.Background(), `SELECT id FROM customers WHERE old_id = $1`, oldCustomerId).Scan(&customerId)
			if err != nil {
				fmt.Println("Erro ao buscar customer_id:", err)
				atomic.AddInt64(&errorCount, 1)
				return
			}

			_, err = dbNewPool.Exec(context.Background(),
				`INSERT INTO address_customers (address_id, customer_id, is_default)
				 VALUES ($1, $2, $3)`,
				addressId,
				customerId,
				addrWithCustomer.IsDefault,
			)
			if err != nil {
				fmt.Println("Erro ao inserir relacionamento address_customer:", err)
				atomic.AddInt64(&errorCount, 1)
				return
			}
		}

		atomic.AddInt64(&successCount, 1)
	}

	for _, addrWithCustomer := range oldAddresses {
		wg.Add(1)

		go func(addrWithCustomer AddressWithCustomer) {
			defer wg.Done()
			defer bar.Add(1)
			processAddress(addrWithCustomer)
		}(addrWithCustomer)
	}

	wg.Wait()
	bar.Finish()

	fmt.Printf("\n\n=== ESTATÍSTICAS FINAIS ===\n")
	fmt.Printf("Total processados: %d\n", len(oldAddresses))
	fmt.Printf("Sucessos: %d\n", atomic.LoadInt64(&successCount))
	fmt.Printf("Erros: %d\n", atomic.LoadInt64(&errorCount))
	fmt.Printf("Taxa de sucesso: %.2f%%\n", float64(atomic.LoadInt64(&successCount))/float64(len(oldAddresses))*100)
}
