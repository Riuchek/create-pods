package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

var db *sql.DB

func initDB() {
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbName := os.Getenv("DB_NAME")

	connStr := fmt.Sprintf("postgres://%s:%s@%s:5432/%s?sslmode=disable", dbUser, dbPassword, dbHost, dbName)

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Erro ao abrir conexão com banco: %v", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatalf("Erro ao conectar no banco: %v", err)
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS pods_criados (
		id SERIAL PRIMARY KEY,
		nome VARCHAR(255) NOT NULL,
		data_criacao TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		log.Fatalf("Erro ao criar tabela: %v", err)
	}
	fmt.Println("Banco de dados conectado e tabela verificada!")
}

func main() {
	initDB()
	defer db.Close()

	config, err := rest.InClusterConfig()
	if err != nil {
		panic(err.Error())
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		panic(err.Error())
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello World from Go no Kubernetes!\n")
	})

	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		podCreated, err := clientset.CoreV1().Pods("default").Create(context.TODO(), &v1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				GenerateName: "mpcr-",
			},
			Spec: v1.PodSpec{
				Containers: []v1.Container{
					{
						Name:  "container-hellogo",
						Image: "riuchek/hellogo:v1",
					},
				},
			},
		}, metav1.CreateOptions{})

		if err != nil {
			fmt.Fprintf(w, "Erro ao criar pod: %s\n", err.Error())
			return
		}

		_, dbErr := db.Exec("INSERT INTO pods_criados (nome) VALUES ($1)", podCreated.Name)
		if dbErr != nil {
			fmt.Fprintf(w, "Pod criado (%s), mas erro ao salvar no DB: %s\n", podCreated.Name, dbErr.Error())
			return
		}

		fmt.Fprintf(w, "Pod criado e salvo no Banco com sucesso! Nome: %s\n", podCreated.Name)
	})

	http.HandleFunc("/pods", func(w http.ResponseWriter, r *http.Request) {

		pods, err := clientset.CoreV1().Pods("default").List(context.TODO(), metav1.ListOptions{})

		if err != nil {
			fmt.Fprintf(w, "Erro ao buscar pods: %s\n", err.Error())
			return
		}

		fmt.Fprintf(w, "Lista de Pods:\n")
		for _, pod := range pods.Items {
			fmt.Fprintf(w, "Nome do Pod: %s\n", pod.Name)
		}
	})

	http.HandleFunc("/db-pods", func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query("SELECT id, nome, data_criacao FROM pods_criados ORDER BY id DESC")
		if err != nil {
			fmt.Fprintf(w, "Erro ao buscar no banco: %s\n", err.Error())
			return
		}
		defer rows.Close()

		fmt.Fprintf(w, "--- Pods Salvos no Cloud SQL ---\n")
		for rows.Next() {
			var id int
			var nome, data string
			if err := rows.Scan(&id, &nome, &data); err != nil {
				continue
			}
			fmt.Fprintf(w, "[%d] %s (Criado em: %s)\n", id, nome, data)
		}
	})

	fmt.Println("Servidor rodando na porta 8080...")
	http.ListenAndServe(":8080", nil)
}
