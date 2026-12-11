package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestMain(m *testing.M) {
	jwtSecret = []byte("chave-de-teste")
	os.Exit(m.Run())
}

func executar(mux http.Handler, metodo, caminho string,
	corpo, token string) *httptest.ResponseRecorder {
	var leitor io.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestRegistroELogin(t *testing.T) {
	mux := novoMux(NovoRepositorio())
	rec := executar(mux, "POST", "/registro",
		`{"email":"ana@ex.com","senha":"senha123"}`, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("registro status = %d", rec.Code)
	}
	rec = executar(mux, "POST", "/registro",
		`{"email":"ana@ex.com","senha":"senha123"}`, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("duplicado status = %d", rec.Code)
	}
	rec = executar(mux, "POST", "/login",
		`{"email":"ana@ex.com","senha":"senha123"}`, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d", rec.Code)
	}
	var corpo map[string]string
	err := json.NewDecoder(rec.Body).Decode(&corpo)
	if err != nil {
		t.Fatalf("decodificar login: %v", err)
	}
	token := corpo["token"]
	if token == "" {
		t.Fatal("login sem token")
	}
	rec = executar(mux, "GET", "/perfil", "", token)
	if rec.Code != http.StatusOK {
		t.Fatalf("perfil status = %d", rec.Code)
	}
}

func TestLoginSenhaErrada(t *testing.T) {
	mux := novoMux(NovoRepositorio())
	executar(mux, "POST", "/registro",
		`{"email":"ana@ex.com","senha":"senha123"}`, "")
	rec := executar(mux, "POST", "/login",
		`{"email":"ana@ex.com","senha":"errada"}`, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestPerfilSemToken(t *testing.T) {
	mux := novoMux(NovoRepositorio())
	rec := executar(mux, "GET", "/perfil", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestPerfilTokenAdulterado(t *testing.T) {
	token, err := GerarJWT("ana@ex.com")
	if err != nil {
		t.Fatalf("gerar token: %v", err)
	}
	adulterado := token[:len(token)-2] + "xx"
	mux := novoMux(NovoRepositorio())
	rec := executar(mux, "GET", "/perfil", "", adulterado)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestValidarJWTSemSub(t *testing.T) {
	claims := jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(
			time.Now().Add(time.Hour)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := token.SignedString(jwtSecret)
	if err != nil {
		t.Fatalf("assinar token: %v", err)
	}
	if _, err := ValidarJWT(s); err == nil {
		t.Fatal("token sem sub aceito")
	}
}

func TestValidarJWTExpirado(t *testing.T) {
	claims := jwt.RegisteredClaims{
		Subject: "ana@ex.com",
		ExpiresAt: jwt.NewNumericDate(
			time.Now().Add(-time.Hour)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := token.SignedString(jwtSecret)
	if err != nil {
		t.Fatalf("assinar token: %v", err)
	}
	if _, err := ValidarJWT(s); err == nil {
		t.Fatal("token expirado aceito")
	}
}

func TestValidarJWTChaveErrada(t *testing.T) {
	claims := jwt.RegisteredClaims{
		Subject: "ana@ex.com",
		ExpiresAt: jwt.NewNumericDate(
			time.Now().Add(time.Hour)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := token.SignedString([]byte("outra-chave"))
	if err != nil {
		t.Fatalf("assinar token: %v", err)
	}
	if _, err := ValidarJWT(s); err == nil {
		t.Fatal("token com outra chave aceito")
	}
}
