package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"sync"
	"time"

	auth "github.com/bayudagr/be-ofs-service/modules/auth"
	moduleMyspecimen "github.com/bayudagr/be-ofs-service/modules/myspecimen"
	moduleSysSetting "github.com/bayudagr/be-ofs-service/modules/setting/sys"
	moduleSpecimen "github.com/bayudagr/be-ofs-service/modules/specimen"
	"github.com/bayudagr/be-ofs-service/shared/response"
	"github.com/bayudagr/be-ofs-service/shared/utils/config"

	"github.com/gorilla/mux"
	_ "github.com/joho/godotenv/autoload"
	"github.com/rs/cors"
	"go.elastic.co/apm/module/apmgorilla/v2"
)

func initiator(ctx context.Context) context.Context {
	// connection.InitDBPortal(ctx)
	config.NewConfig("./config")

	return ctx
}

func main() {
	ctx := initiator(context.Background())
	httpAddr := flag.String("http", ":9001", "http listen address")

	// initializing a new router using the gorilla/mux package
	handler := mux.NewRouter()
	// any HTTP requests handled by the gorilla/mux router will be reported as transactions to the Elastic APM server.
	apmgorilla.Instrument(handler)

	handler.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// index api

		responseHealth := make(map[string]any)
		responseHealth["ok"] = true

		responseHealth["server_time"] = time.Now()

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(responseHealth)
	})

	apiHandler := handler.PathPrefix("/").Subrouter()
	apiHandler.Use(response.CommonMiddleware)

	auth.Init(ctx, apiHandler)
	moduleSpecimen.Init(ctx, apiHandler)
	moduleMyspecimen.Init(ctx, apiHandler)
	moduleSysSetting.Init(ctx, apiHandler)

	corsMiddleware := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"OPTIONS", "GET", "POST", "PUT"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	handlers := corsMiddleware.Handler(handler)

	srv := &http.Server{
		Addr:    *httpAddr,
		Handler: handlers,
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		fmt.Println("listening on port", *httpAddr)
		if err := srv.ListenAndServe(); err != nil {
			fmt.Println(err)
			panic(err)
		}
	}()

	wg.Wait()
}
