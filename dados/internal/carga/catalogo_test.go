package carga

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/armando-couto/crm-ia/dados/internal/config"
)

// Recursos como o dados.gov.br listou em 08/12/2026.
const catalogoReal = `{"resources":[
 {"titulo":"Nota Técnica RFB/Cocad nº 47/2024","link":"https://www.gov.br/receitafederal/dados/nota_cocad_no_47_2024.pdf/"},
 {"titulo":"Dicionário de dados do CNPJ","link":"https://www.gov.br/receitafederal/dados/cnpj-metadados.pdf"},
 {"titulo":"Regimes Tributários","link":"https://arquivos.receitafederal.gov.br/index.php/s/MPPfFit7g7zdA8C"},
 {"titulo":"Inscrições no CNPJ","link":"https://arquivos.receitafederal.gov.br/index.php/s/YggdBLfdninEJX9"}]}`

func TestPastaCNPJNoCatalogo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("chave-api-dados-abertos") != "chave" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(catalogoReal))
	}))
	defer srv.Close()

	u, err := PastaCNPJNoCatalogo(context.Background(), srv.Client(), srv.URL, "chave")
	if err != nil {
		t.Fatal(err)
	}
	if u != "https://arquivos.receitafederal.gov.br/public.php/dav/files/YggdBLfdninEJX9/" {
		t.Fatalf("pasta errada: %s", u)
	}
	if _, err := PastaCNPJNoCatalogo(context.Background(), srv.Client(), srv.URL, "outra"); err == nil {
		t.Fatal("401 deveria virar erro")
	}
}

func TestEscolherPastaCNPJSemRecurso(t *testing.T) {
	if _, err := EscolherPastaCNPJ([]RecursoCatalogo{{Titulo: "Regimes Tributários", Link: "https://arquivos.receitafederal.gov.br/index.php/s/X1"}}); err == nil {
		t.Fatal("só o de regimes não serve")
	}
}

func TestPastaRegimesNoCatalogo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(catalogoReal))
	}))
	defer srv.Close()
	u, err := PastaRegimesNoCatalogo(context.Background(), srv.Client(), srv.URL, "chave")
	if err != nil || u != "https://arquivos.receitafederal.gov.br/public.php/dav/files/MPPfFit7g7zdA8C/" {
		t.Fatalf("pasta dos regimes: %q %v", u, err)
	}
	if _, err := EscolherPastaRegimes([]RecursoCatalogo{{Titulo: "Inscrições no CNPJ", Link: "https://arquivos.receitafederal.gov.br/index.php/s/X1"}}); err == nil {
		t.Fatal("sem recurso de regimes deveria falhar")
	}
}

func TestEnderecoDosRegimesCaiNoConfigurado(t *testing.T) {
	falha := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusInternalServerError) }))
	defer falha.Close()
	s := Novo(config.Config{RegimesURL: "https://fixo.invalid/", CatalogoCNPJ: falha.URL, ChaveDadosGovBR: "chave"})
	if u := s.enderecoRegimes(context.Background()); u != "https://fixo.invalid/" {
		t.Fatalf("catálogo fora do ar: %q", u)
	}
	s = Novo(config.Config{RegimesURL: "", RegimesURLFixa: true, CatalogoCNPJ: falha.URL, ChaveDadosGovBR: "chave"})
	if u := s.enderecoRegimes(context.Background()); u != "" {
		t.Fatalf("fonte desligada: %q", u)
	}
}
