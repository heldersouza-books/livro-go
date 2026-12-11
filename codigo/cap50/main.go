package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/workqueue"
)

type PodController struct {
	clientset kubernetes.Interface
	queue     workqueue.RateLimitingInterface
	informer  cache.SharedIndexInformer
}

func NovoPodController() (*PodController, error) {
	kubeconfig := os.Getenv("KUBECONFIG")
	config, err := clientcmd.BuildConfigFromFlags(
		"", kubeconfig)
	if err != nil {
		config, err = rest.InClusterConfig()
		if err != nil {
			return nil, fmt.Errorf(
				"erro ao carregar config: %w", err)
		}
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf(
			"erro ao criar cliente: %w", err)
	}

	limitador := workqueue.DefaultControllerRateLimiter()
	queue := workqueue.NewRateLimitingQueue(limitador)

	informer := cache.NewSharedIndexInformer(
		&cache.ListWatch{
			ListFunc: func(o metav1.ListOptions) (
				runtime.Object, error,
			) {
				return clientset.CoreV1().Pods("").
					List(context.Background(), o)
			},
			WatchFunc: func(o metav1.ListOptions) (
				watch.Interface, error,
			) {
				return clientset.CoreV1().Pods("").
					Watch(context.Background(), o)
			},
		},
		&corev1.Pod{},
		time.Minute,
		cache.Indexers{},
	)

	informer.AddEventHandler(
		cache.ResourceEventHandlerFuncs{
			AddFunc: func(obj interface{}) {
				pod, ok := obj.(*corev1.Pod)
				if !ok {
					return
				}
				chave, err := cache.
					MetaNamespaceKeyFunc(pod)
				if err != nil {
					return
				}
				queue.Add(chave)
			},
		})

	return &PodController{
		clientset: clientset,
		queue:     queue,
		informer:  informer,
	}, nil
}

func (c *PodController) ProcessarProximoItem(
	ctx context.Context,
) bool {
	obj, encerrar := c.queue.Get()
	if encerrar {
		return false
	}
	defer c.queue.Done(obj)

	chave, ok := obj.(string)
	if !ok {
		c.queue.Forget(obj)
		return true
	}
	if err := c.processarPod(ctx, chave); err != nil {
		slog.Error("erro ao processar pod",
			"pod", chave, "erro", err)
		c.queue.AddRateLimited(chave)
		return true
	}

	c.queue.Forget(chave)
	return true
}

func (c *PodController) processarPod(
	ctx context.Context, chave string,
) error {
	namespace, nome, err :=
		cache.SplitMetaNamespaceKey(chave)
	if err != nil {
		return fmt.Errorf(
			"chave invalida %q: %w", chave, err)
	}
	pod, err := c.clientset.CoreV1().
		Pods(namespace).
		Get(ctx, nome, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf(
			"erro ao buscar pod %s: %w", chave, err)
	}

	slog.Info("pod criado",
		"nome", pod.Name,
		"namespace", pod.Namespace,
		"status", pod.Status.Phase)
	return nil
}

func (c *PodController) Rodar(ctx context.Context) {
	defer c.queue.ShutDown()

	go func() {
		<-ctx.Done()
		c.queue.ShutDown()
	}()

	go c.informer.Run(ctx.Done())

	if !cache.WaitForCacheSync(
		ctx.Done(), c.informer.HasSynced,
	) {
		slog.Error("erro ao sincronizar cache")
		return
	}

	for c.ProcessarProximoItem(ctx) {
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigint := make(chan os.Signal, 1)
	signal.Notify(sigint, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigint
		cancel()
	}()

	controlador, err := NovoPodController()
	if err != nil {
		slog.Error("erro ao criar controlador",
			"erro", err)
		os.Exit(1)
	}

	slog.Info("controlador iniciado")
	controlador.Rodar(ctx)
}
