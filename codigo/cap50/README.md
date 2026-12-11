# Projeto do Capítulo 50: Controller simples com client-go

Controller do Kubernetes que observa a criação de Pods e reage a eles, usando client-go com informers e workqueue.

## Como executar

```bash
cd codigo/cap50

# construir
go build ./...

# verificar
go vet ./...

# testes (usam o cliente falso do client-go; não exigem cluster)
go test -race ./...

# rodar em um cluster Kubernetes (ou minikube/kind)
export KUBECONFIG=~/.kube/config   # necessário fora do cluster
go run .
```

Dentro de um cluster Kubernetes, omita `KUBECONFIG`: o código usa `rest.InClusterConfig`.
