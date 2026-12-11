package main

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/util/workqueue"
)

func TestProcessarPodComChave(t *testing.T) {
	pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{
		Name: "meu-pod", Namespace: "default",
	}}
	c := &PodController{
		clientset: fake.NewSimpleClientset(pod),
		queue: workqueue.NewRateLimitingQueue(
			workqueue.DefaultControllerRateLimiter()),
	}
	if err := c.processarPod(
		context.Background(), "default/meu-pod",
	); err != nil {
		t.Fatalf("esperava sucesso, obteve %v", err)
	}
}

func TestProcessarPodSemNamespaceFalha(t *testing.T) {
	pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{
		Name: "meu-pod", Namespace: "default",
	}}
	c := &PodController{
		clientset: fake.NewSimpleClientset(pod),
		queue: workqueue.NewRateLimitingQueue(
			workqueue.DefaultControllerRateLimiter()),
	}
	if err := c.processarPod(
		context.Background(), "meu-pod",
	); err == nil {
		t.Fatal("esperava erro: chave sem namespace")
	}
}

func TestProcessarProximoItem(t *testing.T) {
	pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{
		Name: "meu-pod", Namespace: "default",
	}}
	queue := workqueue.NewRateLimitingQueue(
		workqueue.DefaultControllerRateLimiter())
	c := &PodController{
		clientset: fake.NewSimpleClientset(pod),
		queue:     queue,
	}
	queue.Add("default/meu-pod")
	if !c.ProcessarProximoItem(context.Background()) {
		t.Fatal("esperava true: item processado")
	}
	if queue.Len() != 0 {
		t.Fatalf("esperava fila vazia, obteve %d", queue.Len())
	}
}

func TestRodarEncerraComContexto(t *testing.T) {
	cliente := fake.NewSimpleClientset()
	informer := cache.NewSharedIndexInformer(
		&cache.ListWatch{
			ListFunc: func(o metav1.ListOptions) (
				runtime.Object, error,
			) {
				return cliente.CoreV1().Pods("").
					List(context.Background(), o)
			},
			WatchFunc: func(o metav1.ListOptions) (
				watch.Interface, error,
			) {
				return cliente.CoreV1().Pods("").
					Watch(context.Background(), o)
			},
		},
		&corev1.Pod{},
		time.Minute,
		cache.Indexers{},
	)
	c := &PodController{
		clientset: cliente,
		queue: workqueue.NewRateLimitingQueue(
			workqueue.DefaultControllerRateLimiter()),
		informer: informer,
	}
	ctx, cancel := context.WithCancel(context.Background())
	pronto := make(chan struct{})
	go func() {
		c.Rodar(ctx)
		close(pronto)
	}()
	time.Sleep(200 * time.Millisecond)
	cancel()
	select {
	case <-pronto:
	case <-time.After(5 * time.Second):
		t.Fatal("Rodar nao retornou apos cancelar")
	}
}

func TestNovoPodControllerSemCluster(t *testing.T) {
	t.Setenv("KUBECONFIG",
		filepath.Join(t.TempDir(), "config"))
	if _, err := NovoPodController(); err == nil {
		t.Fatal("esperava erro sem cluster")
	}
}
