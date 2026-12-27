package restclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDoJSONNormalizaBarrasEntreBaseURLEEndpoint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/transferencia" {
			t.Errorf("caminho recebido = %q, esperado %q", r.URL.Path, "/api/transferencia")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	api := API{
		baseURL: srv.URL + "/api/",
		client:  srv.Client(),
	}

	var out map[string]bool
	err := api.doJSON(context.Background(), http.MethodPost, "/transferencia", map[string]string{"id": "1"}, &out)
	if err != nil {
		t.Fatalf("doJSON retornou erro: %v", err)
	}
	if !out["ok"] {
		t.Fatalf("resposta decodificada inesperada: %+v", out)
	}
}
