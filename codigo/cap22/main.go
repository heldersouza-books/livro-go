package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtSecret []byte

type Usuario struct {
	ID        int    `json:"id"`
	Email     string `json:"email"`
	SenhaHash string `json:"-"`
}

type Repositorio struct {
	mu       sync.RWMutex
	usuarios map[string]Usuario
	proximo  int
}

func NovoRepositorio() *Repositorio {
	return &Repositorio{
		usuarios: make(map[string]Usuario),
		proximo:  1,
	}
}

func (r *Repositorio) Criar(
	email, senha string) (Usuario, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.usuarios[email]; ok {
		return Usuario{}, errors.New("email ja cadastrado")
	}
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(senha), bcrypt.DefaultCost)
	if err != nil {
		return Usuario{}, err
	}
	u := Usuario{
		ID: r.proximo, Email: email, SenhaHash: string(hash),
	}
	r.proximo++
	r.usuarios[email] = u
	return u, nil
}

func (r *Repositorio) BuscarPorEmail(
	email string) (Usuario, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	u, ok := r.usuarios[email]
	return u, ok
}

func GerarJWT(email string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject: email,
		ExpiresAt: jwt.NewNumericDate(
			time.Now().Add(24 * time.Hour)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func ValidarJWT(tokenStr string) (string, error) {
	chave := func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf(
				"metodo de assinatura inesperado: %v",
				token.Header["alg"])
		}
		return jwtSecret, nil
	}
	token, err := jwt.Parse(tokenStr, chave)
	if err != nil {
		return "", err
	}
	if !token.Valid {
		return "", errors.New("token invalido")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("token invalido")
	}
	sub, ok := claims["sub"].(string)
	if !ok || sub == "" {
		return "", errors.New("token invalido")
	}
	return sub, nil
}

func autenticado(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			http.Error(w, "token ausente", http.StatusUnauthorized)
			return
		}
		partes := strings.Split(auth, " ")
		if len(partes) != 2 || partes[0] != "Bearer" {
			http.Error(w,
				"formato de token invalido",
				http.StatusUnauthorized)
			return
		}
		_, err := ValidarJWT(partes[1])
		if err != nil {
			http.Error(w, "token invalido", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func registroHandler(repo *Repositorio) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Email string `json:"email"`
			Senha string `json:"senha"`
		}
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "json invalido", http.StatusBadRequest)
			return
		}
		if req.Email == "" || req.Senha == "" {
			http.Error(w,
				"email e senha sao obrigatorios",
				http.StatusBadRequest)
			return
		}
		_, err = repo.Criar(req.Email, req.Senha)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		resposta := map[string]string{
			"mensagem": "usuario cadastrado",
		}
		err = json.NewEncoder(w).Encode(resposta)
		if err != nil {
			slog.Error("falha ao responder registro", "erro", err)
		}
	}
}

func loginHandler(repo *Repositorio) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Email string `json:"email"`
			Senha string `json:"senha"`
		}
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			http.Error(w, "json invalido", http.StatusBadRequest)
			return
		}
		u, ok := repo.BuscarPorEmail(req.Email)
		if !ok {
			http.Error(w,
				"credenciais invalidas",
				http.StatusUnauthorized)
			return
		}
		err = bcrypt.CompareHashAndPassword(
			[]byte(u.SenhaHash), []byte(req.Senha))
		if err != nil {
			http.Error(w,
				"credenciais invalidas",
				http.StatusUnauthorized)
			return
		}
		token, err := GerarJWT(u.Email)
		if err != nil {
			http.Error(w,
				"erro ao gerar token",
				http.StatusInternalServerError)
			return
		}
		resposta := map[string]string{"token": token}
		err = json.NewEncoder(w).Encode(resposta)
		if err != nil {
			slog.Error("falha ao responder login", "erro", err)
		}
	}
}

func perfilHandler(w http.ResponseWriter, r *http.Request) {
	resposta := map[string]string{
		"mensagem": "acesso autorizado",
	}
	err := json.NewEncoder(w).Encode(resposta)
	if err != nil {
		slog.Error("falha ao responder perfil", "erro", err)
	}
}

func novoMux(repo *Repositorio) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/registro", registroHandler(repo))
	mux.HandleFunc("/login", loginHandler(repo))
	mux.HandleFunc("/perfil", autenticado(perfilHandler))
	return mux
}

func main() {
	jwtSecret = []byte(os.Getenv("JWT_SECRET"))
	if len(jwtSecret) == 0 {
		log.Fatal("defina a variavel JWT_SECRET")
	}
	repo := NovoRepositorio()
	mux := novoMux(repo)

	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}
	slog.Info("servidor de autenticacao iniciado",
		"porta", porta)
	if err := http.ListenAndServe(":"+porta, mux); err != nil {
		slog.Error("erro ao iniciar servidor", "erro", err)
	}
}
