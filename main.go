package main

import (
	"context"
	"fmt"
	"net/http"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func main() {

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

		fmt.Fprintf(w, "Pod criado com sucesso! O nome dele é: %s\n", podCreated.Name)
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

	fmt.Println("Servidor rodando na porta 8080...")
	http.ListenAndServe(":8080", nil)
}
