package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, rota, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, rota, leitor)
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := pedir(t, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara960" || corpo["porta"] != float64(9600) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestDemoAPI(t *testing.T) {
	rec := pedir(t, http.MethodGet, "/api/demo", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d corpo %s", rec.Code, rec.Body.String())
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Acertos != 14 || r.TotalTeste != 15 || !r.Simulacao {
		t.Fatalf("demo API: %+v", r)
	}
}

func TestCalibrarAPI(t *testing.T) {
	entrada, _ := json.Marshal(EntradaDemo())
	rec := pedir(t, http.MethodPost, "/api/calibrar", string(entrada))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d corpo %s", rec.Code, rec.Body.String())
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.AcuraciaPct != 93.3 {
		t.Fatalf("acurácia %.1f", r.AcuraciaPct)
	}
	if rec := pedir(t, http.MethodPost, "/api/calibrar", "{quebrado"); rec.Code != http.StatusBadRequest {
		t.Fatalf("JSON quebrado: status %d", rec.Code)
	}
	if rec := pedir(t, http.MethodGet, "/api/calibrar", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET calibrar: status %d", rec.Code)
	}
}

func TestPagina(t *testing.T) {
	rec := pedir(t, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	pagina := rec.Body.String()
	for _, trecho := range []string{"Bancada de Protético", "NÃO é dispositivo médico",
		"Mão mecânica articulada", "Matriz de confusão", "Manômetro de conforto", "127.0.0.1:9600"} {
		if !strings.Contains(pagina, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if rec := pedir(t, http.MethodGet, "/nada", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida: status %d", rec.Code)
	}
}
