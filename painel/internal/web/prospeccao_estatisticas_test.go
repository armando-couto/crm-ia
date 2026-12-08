package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Números da base para a tela inicial da prospecção e os campos novos da
// ficha (regimes por ano, dívida por trimestre, filiais, faixa etária dos
// sócios) e da contagem: o painel repassa sem filtrar nem cobrar.

const estatisticasFalsas = `{"empresas_ativas":28700000,"socios":25100000,"empresas_com_divida":1900000,"divida_total":3.5e12,` +
	`"referencia_cnpj":"2026-11","referencia_pgfn":"2026-T3","referencia_regimes":"2025","atualizada_em":"2026-11-15T03:00:00Z",` +
	`"variacao":{"empresas_ativas":0.42,"socios":null,"empresas_com_divida":-1.3}}`

// fichaCompletaFalsa é uma ficha com todos os campos novos do contrato.
func fichaCompletaFalsa(cnpj string, pf bool) map[string]any {
	f := fichaFalsa(cnpj, pf)
	f["simples_opcao"] = "2018-01-01"
	f["simples_exclusao"] = nil
	f["mei_opcao"] = nil
	f["mei_exclusao"] = nil
	f["regimes_historico"] = []map[string]any{{"ano": 2024, "regime": "lucro_presumido"}, {"ano": 2025, "regime": "lucro_real"}}
	f["dividas_historico"] = []map[string]any{{"referencia": "2026-T3", "total": 1500.5, "inscricoes": 2}}
	f["filiais"] = []map[string]any{{"cnpj": cnpj, "nome_fantasia": "MATRIZ", "abertura": "2010-05-01", "municipio": "FORTALEZA", "uf": "CE",
		"matriz": true, "situacao": "ativa", "divida_total": nil}}
	f["filiais_total"] = 1
	f["socios"] = []map[string]any{{"nome": "SOCIO 1", "faixa_etaria": "41 a 50 anos"}}
	return f
}

func TestEstatisticasDaBase(t *testing.T) {
	a := montar(t, true)
	a.licenciar("profissional")
	a.dados.mu.Lock()
	a.dados.responder = func(w http.ResponseWriter, r *http.Request, _ []byte) bool {
		if r.URL.Path != "/v1/estatisticas" {
			return false
		}
		_, _ = w.Write([]byte(estatisticasFalsas))
		return true
	}
	a.dados.mu.Unlock()

	exigirErro(t, a.pedir("GET", "/estatisticas", "", nil), http.StatusUnauthorized, "nao_autorizado")
	r := a.api("GET", "/estatisticas?q=ignorado", nil)
	if r.status != http.StatusOK || r.corpo["empresas_ativas"] != float64(28700000) || r.corpo["referencia_regimes"] != "2025" {
		t.Fatalf("estatísticas: %d %s", r.status, r.bruto)
	}
	v, _ := r.corpo["variacao"].(map[string]any)
	if v == nil || v["empresas_ativas"] != 0.42 || v["socios"] != nil || v["empresas_com_divida"] != -1.3 {
		t.Fatalf("variação deve vir como o serviço mandou: %s", r.bruto)
	}
	if a.dados.total("GET /v1/estatisticas") != 1 || a.dados.total("q=ignorado") != 0 {
		t.Fatalf("o painel repassa só o caminho, sem a consulta do app: %v", a.dados.chamadas)
	}
	if a.usado() != 0 {
		t.Fatal("as estatísticas da base são grátis")
	}

	// Mesmo limite por minuto dos catálogos (compartilhado com eles).
	for {
		if ok, _ := a.srv.limites.permitir("acme|catalogos", limiteCatalogos, time.Minute); !ok {
			break
		}
	}
	exigirErro(t, a.api("GET", "/estatisticas", nil), http.StatusTooManyRequests, "limite_requisicoes")

	// Serviço fora do ar ou sem o serviço configurado: 503 com as duas chaves.
	b := montar(t, true)
	b.licenciar("profissional")
	b.dados.srv.Close()
	exigirErro(t, b.api("GET", "/estatisticas", nil), http.StatusServiceUnavailable, "base_em_carga")
	sem := montar(t, false)
	sem.licenciar("profissional")
	exigirErro(t, sem.api("GET", "/estatisticas", nil), http.StatusServiceUnavailable, "base_em_carga")
}

func TestCamposNovosPassamPeloPainel(t *testing.T) {
	a := montar(t, true)
	a.licenciar("profissional")
	const pj, pf = "00000001000191", "00000002000172"
	a.dados.pf[pf] = true
	a.dados.mu.Lock()
	a.dados.responder = func(w http.ResponseWriter, r *http.Request, corpo []byte) bool {
		switch {
		case r.URL.Path == "/v1/empresas/contagem":
			_, _ = w.Write([]byte(`{"total":10,"total_modo":"exato","parciais":{"com_celular":5,"com_email":4,"com_divida":1,` +
				`"com_fixo":3,"com_email_corporativo":2,"com_email_pessoal":null}}`))
		case r.URL.Path == "/v1/empresas/detalhes":
			var in struct {
				CNPJs []string `json:"cnpjs"`
			}
			_ = json.Unmarshal(corpo, &in)
			itens := []map[string]any{}
			for _, c := range in.CNPJs {
				itens = append(itens, fichaCompletaFalsa(c, a.dados.pf[c]))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"itens": itens, "nao_encontrados": []string{}})
		case strings.HasPrefix(r.URL.Path, "/v1/empresas/"):
			c := strings.TrimPrefix(r.URL.Path, "/v1/empresas/")
			_ = json.NewEncoder(w).Encode(fichaCompletaFalsa(c, a.dados.pf[c]))
		default:
			return false
		}
		return true
	}
	a.dados.mu.Unlock()

	r := a.api("POST", "/contagem", `{"filtros":{"ufs":["CE"],"cnae_prefixos":["G","45"]}}`)
	p, _ := r.corpo["parciais"].(map[string]any)
	if r.status != http.StatusOK || p["com_fixo"] != float64(3) || p["com_email_corporativo"] != float64(2) || p["com_email_pessoal"] != nil {
		t.Fatalf("parciais novas da contagem: %d %s", r.status, r.bruto)
	}
	if !strings.Contains(string(a.dados.ultimoCorpo()), `"cnae_prefixos":["G","45"]`) {
		t.Fatalf("seção do CNAE deve chegar ao serviço como veio: %s", a.dados.ultimoCorpo())
	}

	conferir := func(nome string, ficha map[string]any, comSocios bool) {
		t.Helper()
		for _, campo := range []string{"simples_opcao", "simples_exclusao", "mei_opcao", "mei_exclusao", "regimes_historico", "dividas_historico", "filiais", "filiais_total"} {
			if _, ok := ficha[campo]; !ok {
				t.Fatalf("%s: campo %q sumiu no painel: %v", nome, campo, ficha)
			}
		}
		if len(ficha["regimes_historico"].([]any)) != 2 || len(ficha["filiais"].([]any)) != 1 || ficha["filiais_total"] != float64(1) {
			t.Fatalf("%s: históricos e filiais: %v", nome, ficha)
		}
		socios := ficha["socios"].([]any)
		if comSocios && (len(socios) != 1 || socios[0].(map[string]any)["faixa_etaria"] != "41 a 50 anos") {
			t.Fatalf("%s: faixa etária do sócio: %v", nome, socios)
		}
	}

	// Ficha avulsa: os campos novos passam; pessoa física continua sem contatos e sem sócios.
	r = a.api("GET", "/cnpj/"+pj, nil)
	if r.status != http.StatusOK {
		t.Fatalf("ficha: %d %s", r.status, r.bruto)
	}
	conferir("ficha", r.corpo, true)
	r = a.api("GET", "/cnpj/"+pf, nil)
	if r.status != http.StatusOK || len(r.corpo["socios"].([]any)) != 0 || len(r.corpo["telefones"].([]any)) != 0 || strings.Contains(r.bruto, "41 a 50") {
		t.Fatalf("ficha de pessoa física: %s", r.bruto)
	}
	conferir("ficha pf", r.corpo, false)

	// Extração: as fichas saem inteiras.
	r = a.api("POST", "/extracoes", map[string]any{"pedido_id": "lista-x", "cnpjs": []string{pj}})
	if r.status != http.StatusOK {
		t.Fatalf("extração: %d %s", r.status, r.bruto)
	}
	conferir("extração", r.corpo["itens"].([]any)[0].(map[string]any), true)
}
