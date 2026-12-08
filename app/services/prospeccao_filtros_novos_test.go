package services_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/armando-couto/crm-ia/app/models"
	"github.com/armando-couto/crm-ia/app/services"
	"github.com/armando-couto/crm-ia/app/utils"
)

// Filtros da pesquisa ampliada (regime, endereço, raio, habitantes, tipo de
// e-mail e sócio), o município mais próximo e o regime na ficha e no CSV.

func TestMunicipioProximoNaPlataforma(t *testing.T) {
	antes := utils.Cfg
	utils.Cfg.TokenInterno = "token-do-ambiente-de-teste"
	t.Cleanup(func() { utils.Cfg = antes })
	var consulta string
	chamadas := 0
	painelSimulado(t, func(w http.ResponseWriter, r *http.Request) {
		chamadas++
		if r.Method != http.MethodGet || r.URL.Path != "/prospeccao/municipios/proximo" {
			responder(w, 404, map[string]string{"erro": "não encontrado"})
			return
		}
		consulta = r.URL.RawQuery
		responder(w, 200, map[string]any{"codigo": 1389, "nome": "FORTALEZA", "uf": "CE", "distancia_km": 2.4})
	})
	m, err := services.PlataformaMunicipioProximo(context.Background(), -3.7319, -38.5267)
	if err != nil || m.Codigo != 1389 || m.Nome != "FORTALEZA" || m.UF != "CE" || m.DistanciaKm != 2.4 {
		t.Fatalf("município próximo: %+v, %v", m, err)
	}
	if consulta != "lat=-3.7319&lon=-38.5267" {
		t.Fatalf("consulta enviada ao painel: %q", consulta)
	}
	for _, c := range [][2]float64{{91, 0}, {0, -181}} {
		_, err := services.PlataformaMunicipioProximo(context.Background(), c[0], c[1])
		if e, ok := services.ComoErroPlataforma(err); !ok || e.Codigo != services.CodigoFiltroInvalido || e.Status != http.StatusUnprocessableEntity {
			t.Fatalf("coordenada %v: esperava 422 filtro_invalido, veio %v", c, err)
		}
	}
	if chamadas != 1 {
		t.Fatalf("coordenada inválida não vai ao painel: %d chamadas", chamadas)
	}
}

func TestFiltrosNovosChegamAoPainelEEntramNaChaveDoCache(t *testing.T) {
	antes := utils.Cfg
	utils.Cfg.TokenInterno = "token-do-ambiente-de-teste"
	t.Cleanup(func() { utils.Cfg = antes })
	services.LimparCachesProspeccao()
	t.Cleanup(services.LimparCachesProspeccao)

	var mu sync.Mutex
	corpos := []string{}
	painelSimulado(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		corpos = append(corpos, string(b))
		mu.Unlock()
		switch r.URL.Path {
		case "/prospeccao/contagem":
			responder(w, 200, map[string]any{"total": 7, "total_modo": "exato", "parciais": map[string]any{}})
		case "/prospeccao/previa":
			responder(w, 200, map[string]any{"ordem_aplicada": "razao", "itens": []map[string]any{
				{"cnpj": "11222333000181", "razao_social": "A", "regime": "lucro_presumido"},
				{"cnpj": "12ABC34501DE35", "razao_social": "B", "regime": nil}}})
		default:
			responder(w, 404, map[string]string{"erro": "não encontrado"})
		}
	})
	ctx := context.Background()
	raio, hmin, hmax := 50.0, 10000, 500000
	f := models.ProspFiltros{Regimes: []string{"lucro_presumido", "simples"}, Logradouro: "AV BEIRA MAR", Numero: "100",
		RaioKm: &raio, RaioMunicipio: 1389, HabitantesMin: &hmin, HabitantesMax: &hmax, ComFixo: true,
		EmailTipo: models.EmailTipoCorporativo, SocioNome: "MARIA DA SILVA"}
	if err := f.Validar(); err != nil {
		t.Fatalf("filtro do teste deveria ser válido: %v", err)
	}
	if _, err := services.PlataformaContagemComCache(ctx, f); err != nil {
		t.Fatal(err)
	}
	var enviado map[string]map[string]any
	if err := json.Unmarshal([]byte(corpos[0]), &enviado); err != nil {
		t.Fatal(err)
	}
	fil := enviado["filtros"]
	for chave, quer := range map[string]any{"logradouro": "AV BEIRA MAR", "numero": "100", "raio_km": 50.0, "raio_municipio": 1389.0,
		"habitantes_min": 10000.0, "habitantes_max": 500000.0, "com_fixo": true, "email_tipo": "corporativo", "socio_nome": "MARIA DA SILVA"} {
		if fil[chave] != quer {
			t.Errorf("filtros.%s = %v (quer %v)", chave, fil[chave], quer)
		}
	}
	if r, _ := fil["regimes"].([]any); len(r) != 2 || r[0] != "lucro_presumido" {
		t.Errorf("filtros.regimes = %v", fil["regimes"])
	}

	// Mesmo filtro: cache. Mudou só um campo novo: nova chamada.
	if _, err := services.PlataformaContagemComCache(ctx, f); err != nil {
		t.Fatal(err)
	}
	if len(corpos) != 1 {
		t.Fatalf("contagem idêntica deveria vir do cache: %d chamadas", len(corpos))
	}
	variacoes := []func(*models.ProspFiltros){
		func(g *models.ProspFiltros) { g.Regimes = []string{"simples"} },
		func(g *models.ProspFiltros) { g.Numero = "101" },
		func(g *models.ProspFiltros) { r := 51.0; g.RaioKm = &r },
		func(g *models.ProspFiltros) { g.RaioMunicipio = 1390 },
		func(g *models.ProspFiltros) { h := 1; g.HabitantesMin = &h },
		func(g *models.ProspFiltros) { g.ComFixo = false },
		func(g *models.ProspFiltros) { g.EmailTipo = models.EmailTipoPessoal },
		func(g *models.ProspFiltros) { g.SocioNome = "MARIA DA SILVA SOUZA" },
		func(g *models.ProspFiltros) { g.Logradouro = "RUA" },
	}
	for i, mexer := range variacoes {
		g := f
		g.Regimes = append([]string(nil), f.Regimes...)
		mexer(&g)
		if _, err := services.PlataformaContagemComCache(ctx, g); err != nil {
			t.Fatal(err)
		}
		if len(corpos) != i+2 {
			t.Fatalf("variação %d deveria ir à plataforma (o campo entra na chave do cache)", i)
		}
	}

	// Ordem nova e regime na prévia.
	p, err := services.PlataformaPrevia(ctx, f, models.OrdemRazao, 0)
	if err != nil || len(p.Itens) != 2 || p.Itens[0].Regime == nil || *p.Itens[0].Regime != models.RegimeLucroPresumido || p.Itens[1].Regime != nil {
		t.Fatalf("prévia com regime: %+v, %v", p, err)
	}
	if !strings.Contains(corpos[len(corpos)-1], `"ordem":"razao"`) {
		t.Fatalf("ordem repassada: %s", corpos[len(corpos)-1])
	}
}

func TestRegimeNaExportacao(t *testing.T) {
	regime := models.RegimeLucroReal
	it := &models.ProspItem{CNPJ: "12345678000195", RazaoSocial: "ALFA", Dados: &models.ProspEmpresa{Simples: false, Regime: &regime}}
	col := map[string]string{}
	linha := services.LinhaExportacaoItem(it)
	if len(linha) != len(services.ColunasExportacaoLista) {
		t.Fatalf("colunas: %d de %d", len(linha), len(services.ColunasExportacaoLista))
	}
	for i, c := range services.ColunasExportacaoLista {
		col[c] = linha[i]
	}
	if col["regime_tributario"] != "Lucro real" || col["simples"] != "nao" {
		t.Fatalf("regime no CSV: %+v", col)
	}
	// Ficha antiga, sem o campo: coluna vazia.
	linha = services.LinhaExportacaoItem(&models.ProspItem{CNPJ: "12345678000195", Dados: &models.ProspEmpresa{}})
	for i, c := range services.ColunasExportacaoLista {
		if c == "regime_tributario" && linha[i] != "" {
			t.Fatalf("sem regime a coluna fica vazia: %q", linha[i])
		}
	}
	// O regime não mexe na nota do item.
	base := models.ProspEmpresa{Telefones: []models.ProspTelefone{{Numero: "85999990001", Tipo: models.TelefoneCelular}}, Email: "a@alfa.com.br"}
	comRegime := base
	comRegime.Regime = &regime
	if a, b := services.CalcularNotaItem(&base, nil), services.CalcularNotaItem(&comRegime, nil); a.Nota != b.Nota || len(a.Motivos) != len(b.Motivos) {
		t.Fatalf("regime alterou a nota: %d → %d", a.Nota, b.Nota)
	}
	var e models.ProspEmpresa
	if err := json.Unmarshal([]byte(`{"cnpj":"1","regime":"simples"}`), &e); err != nil || e.Regime == nil || *e.Regime != models.RegimeSimples {
		t.Fatalf("Empresa.regime: %+v %v", e.Regime, err)
	}
	if b, _ := json.Marshal(models.ProspEmpresa{}); !strings.Contains(string(b), `"regime":null`) {
		t.Fatalf("regime ausente sai como null: %s", b)
	}
}
