# Projeto do Capítulo 49: Go em Kubernetes

Serviço Go com Dockerfile multi-stage, probes de saúde, ConfigMap, Secret, HPA e shutdown gracioso.

## Como executar

```bash
cd codigo/cap49

# construir imagem
docker build -t servico-go:v1 .

# aplicar manifests Kubernetes
kubectl apply -f kubernetes/

# verificar pods
kubectl get pods

# testar serviço
kubectl port-forward svc/servico-go 8080:80
curl http://localhost:8080/health
```
