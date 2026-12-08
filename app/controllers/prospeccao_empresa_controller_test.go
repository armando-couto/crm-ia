package controllers_test

import (
	"database/sql"
	"net/http"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

const fichaDaPlataforma = `{"cnpj":"11222333000181","matriz":true,"razao_social":"MERCADO BOM LTDA","nome_fantasia":"MERCADO BOM",
	"natureza":{"codigo":2062,"descricao":"Sociedade Empresária Limitada"},"pessoa_fisica":false,"porte":"epp","capital":50000,
	"abertura":"2015-03-10","situacao":"ATIVA","situacao_desde":"2015-03-10","simples":true,"mei":false,
	"cnae":{"codigo":4711302,"descricao":"Supermercados"},"cnaes_secundarios":[],
	"endereco":{"tipo_logradouro":"RUA","logradouro":"A","numero":"10","complemento":"","bairro":"CENTRO","cep":"60000000","municipio":"FORTALEZA","municipio_codigo":1389,"uf":"CE"},
	"telefones":[{"numero":"85999990000","tipo":"celular","origem":"receita"}],"email":"contato@mercado.teste","email_tipo":"corporativo",
	"socios":[{"nome":"ANA","qualificacao":"Sócio-Administrador","desde":"2015-03-10","tipo":"pf","documento":"***123456**","faixa_etaria":"41 a 50 anos"}],
	"divida":null,"qualidade":90,"referencia":"2026-11","regime":"simples",
	"simples_opcao":"2015-03-10","simples_exclusao":null,"mei_opcao":null,"mei_exclusao":null,
	"regimes_historico":[{"ano":2024,"regime":"simples"}],
	"dividas_historico":[{"referencia":"2026-T3","total":0,"inscricoes":0}],
	"filiais":[{"cnpj":"11222333000262","nome_fantasia":null,"abertura":"2020-01-01","municipio":"SOBRAL","uf":"CE","matriz":false,"situacao":"ativa","divida_total":null}],
	"filiais_total":2}`

func TestProspeccaoEmpresaPagina(t *testing.T) {
	e, mock, _ := newTestApp(t)
	token := adminToken(t)
	p := novaPlataformaDeTeste(t)
	const cnpj = "11222333000181"
	p.responder("/prospeccao/cnpj/"+cnpj, http.StatusOK, fichaDaPlataforma)

	// CNPJ malformado: 422 sem ir à plataforma.
	e.GET("/api/v1/prospeccao/empresas/123").WithHeader("Authorization", "Bearer "+token).
		Expect().Status(http.StatusUnprocessableEntity).JSON().Object().Value("codigo").IsEqual("filtro_invalido")

	esperarBanco := func(comVinculos bool) {
		if comVinculos {
			mock.ExpectQuery("FROM companies c").WithArgs(sqlmock.AnyArg()).
				WillReturnRows(sqlmock.NewRows([]string{"cnpj", "id"}).AddRow(cnpj, 5))
			mock.ExpectQuery("FROM leads").WithArgs(cnpj, sqlmock.AnyArg()).
				WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(9))
			mock.ExpectQuery("FROM prospeccao_listas l").WithArgs(cnpj, 20).
				WillReturnRows(sqlmock.NewRows([]string{"id", "nome"}).AddRow(3, "Mercados de Fortaleza"))
			mock.ExpectQuery("SELECT enriquecimento FROM prospeccao_itens").WithArgs(cnpj).
				WillReturnRows(sqlmock.NewRows([]string{"enriquecimento"}).AddRow([]byte(
					`{"provedor":"wholead","demo":false,"consultado_em":"2026-12-01T10:00:00Z","telefones":[],"emails":[],"pessoas":[],"funcionarios_faixa":"10 a 19","faturamento_faixa":"R$ 1 a 5 mi","site":"https://mercado.teste","observacao":""}`)))
			return
		}
		mock.ExpectQuery("FROM companies c").WillReturnRows(sqlmock.NewRows([]string{"cnpj", "id"}))
		mock.ExpectQuery("FROM leads").WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery("FROM prospeccao_listas l").WillReturnRows(sqlmock.NewRows([]string{"id", "nome"}))
		mock.ExpectQuery("SELECT enriquecimento FROM prospeccao_itens").WillReturnError(sql.ErrNoRows)
	}

	esperarBanco(true)
	obj := e.GET("/api/v1/prospeccao/empresas/11.222.333.0001-81").WithHeader("Authorization", "Bearer "+token).
		Expect().Status(http.StatusOK).JSON().Object()
	emp := obj.Value("empresa").Object()
	emp.Value("cnpj").IsEqual(cnpj)
	emp.Value("simples_opcao").IsEqual("2015-03-10")
	emp.Value("mei_exclusao").IsNull()
	emp.Value("regimes_historico").Array().Length().IsEqual(1)
	emp.Value("dividas_historico").Array().Value(0).Object().Value("referencia").IsEqual("2026-T3")
	emp.Value("filiais").Array().Value(0).Object().Value("situacao").IsEqual("ativa")
	emp.Value("filiais_total").IsEqual(2)
	emp.Value("socios").Array().Value(0).Object().Value("faixa_etaria").IsEqual("41 a 50 anos")
	crm := obj.Value("crm").Object()
	crm.Value("company_id").IsEqual(5)
	crm.Value("lead_id").IsEqual(9)
	crm.Value("listas").Array().Value(0).Object().Value("nome").IsEqual("Mercados de Fortaleza")
	enr := obj.Value("enriquecimento").Object()
	enr.Value("faturamento_faixa").IsEqual("R$ 1 a 5 mi")
	enr.Value("funcionarios_faixa").IsEqual("10 a 19")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}

	// Reabrir a página: a ficha sai do cache (não gasta o limite diário do
	// painel); os vínculos com o CRM são lidos de novo.
	esperarBanco(false)
	obj = e.GET("/api/v1/prospeccao/empresas/"+cnpj).WithHeader("Authorization", "Bearer "+token).
		Expect().Status(http.StatusOK).JSON().Object()
	obj.Value("crm").Object().Value("company_id").IsNull()
	obj.Value("crm").Object().Value("lead_id").IsNull()
	obj.Value("crm").Object().Value("listas").Array().IsEmpty()
	obj.Value("enriquecimento").IsNull()
	if n := p.chamadas["/prospeccao/cnpj/"+cnpj]; n != 1 {
		t.Fatalf("a ficha deveria vir do cache na segunda vez: %d chamadas", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}

	// Ficha de uma base antiga (sem os campos novos): coleções vazias, não nulas.
	const velho = "11444777000161"
	p.responder("/prospeccao/cnpj/"+velho, http.StatusOK, `{"cnpj":"11444777000161","razao_social":"VELHA"}`)
	esperarBanco(false)
	emp = e.GET("/api/v1/prospeccao/empresas/"+velho).WithHeader("Authorization", "Bearer "+token).
		Expect().Status(http.StatusOK).JSON().Object().Value("empresa").Object()
	emp.Value("filiais").Array().IsEmpty()
	emp.Value("regimes_historico").Array().IsEmpty()
	emp.Value("dividas_historico").Array().IsEmpty()
	emp.Value("socios").Array().IsEmpty()

	// CNPJ fora da base: 404; limite diário do painel: 429 com a mensagem dele.
	e.GET("/api/v1/prospeccao/empresas/11444777000242").WithHeader("Authorization", "Bearer "+token).
		Expect().Status(http.StatusNotFound).JSON().Object().Value("codigo").IsEqual("nao_encontrado")
	p.responder("/prospeccao/cnpj/11444777000323", http.StatusTooManyRequests,
		`{"erro":"limite diário de consultas de CNPJ atingido","error":"limite diário de consultas de CNPJ atingido","codigo":"limite_requisicoes","tentar_em_segundos":3600}`)
	resp := e.GET("/api/v1/prospeccao/empresas/11444777000323").WithHeader("Authorization", "Bearer "+token).
		Expect().Status(http.StatusTooManyRequests)
	resp.JSON().Object().Value("error").String().Contains("diário")
	resp.Header("Retry-After").IsEqual("3600")
}

func TestProspeccaoEstatisticas(t *testing.T) {
	e, _, _ := newTestApp(t)
	token := adminToken(t)
	p := novaPlataformaDeTeste(t)
	p.responder("/prospeccao/estatisticas", http.StatusOK, `{"empresas_ativas":28700000,"socios":25000000,"empresas_com_divida":1900000,
		"divida_total":1500000000000.5,"referencia_cnpj":"2026-11","referencia_pgfn":"2026-T3","referencia_regimes":null,
		"atualizada_em":"2026-11-15T03:00:00Z","variacao":{"empresas_ativas":0.42,"socios":null,"empresas_com_divida":-1.3}}`)

	for range 2 {
		obj := e.GET("/api/v1/prospeccao/estatisticas").WithHeader("Authorization", "Bearer "+token).
			Expect().Status(http.StatusOK).JSON().Object()
		obj.Value("empresas_ativas").IsEqual(28700000)
		obj.Value("referencia_regimes").IsNull()
		obj.Value("atualizada_em").IsEqual("2026-11-15T03:00:00Z")
		obj.Value("variacao").Object().Value("empresas_ativas").IsEqual(0.42)
		obj.Value("variacao").Object().Value("socios").IsNull()
	}
	if p.chamadas["/prospeccao/estatisticas"] != 1 {
		t.Fatalf("estatísticas deveriam vir do cache: %d chamadas", p.chamadas["/prospeccao/estatisticas"])
	}

	// Sem cache e com a base em carga: 503 base_em_carga.
	q := novaPlataformaDeTeste(t)
	q.responder("/prospeccao/estatisticas", http.StatusServiceUnavailable, `{"erro":"a base ainda não foi carregada"}`)
	e.GET("/api/v1/prospeccao/estatisticas").WithHeader("Authorization", "Bearer "+token).
		Expect().Status(http.StatusServiceUnavailable).JSON().Object().Value("codigo").IsEqual("base_em_carga")
}

func TestProspeccaoPesquisasRecentes(t *testing.T) {
	e, mock, _ := newTestApp(t)
	token := adminToken(t)

	// Filtro inválido: 422 antes de tocar no banco.
	e.POST("/api/v1/prospeccao/pesquisas-recentes").WithHeader("Authorization", "Bearer "+token).
		WithJSON(map[string]any{"filtros": map[string]any{"portes": []string{"me"}}, "total": 10}).
		Expect().Status(http.StatusUnprocessableEntity).JSON().Object().Value("codigo").IsEqual("filtro_invalido")
	e.POST("/api/v1/prospeccao/pesquisas-recentes").WithHeader("Authorization", "Bearer "+token).
		WithJSON(map[string]any{"filtros": map[string]any{"ufs": []string{"CE"}}, "ordem": "qualquer"}).
		Expect().Status(http.StatusUnprocessableEntity)

	agora := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	mock.ExpectQuery("INSERT INTO prospeccao_pesquisas_recentes").
		WithArgs(int64(1), sqlmock.AnyArg(), `{"ufs":["CE"],"cnae_prefixos":["G"]}`, "relevancia", 321, "exato", "Comércio · CE", "lista").
		WillReturnRows(sqlmock.NewRows([]string{"id", "pesquisada_em"}).AddRow(4, agora))
	mock.ExpectExec("DELETE FROM prospeccao_pesquisas_recentes").WithArgs(int64(1), 5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	obj := e.POST("/api/v1/prospeccao/pesquisas-recentes").WithHeader("Authorization", "Bearer "+token).
		WithJSON(map[string]any{"filtros": map[string]any{"ufs": []string{"ce"}, "cnae_prefixos": []string{"g"}}, "total": 321, "total_modo": "exato",
			"resumo": "  Comércio   ·  CE ", "acao": "lista"}).
		Expect().Status(http.StatusCreated).JSON().Object()
	obj.Value("id").IsEqual(4)
	obj.Value("ordem").IsEqual("relevancia")
	obj.Value("total").IsEqual(321)
	obj.Value("filtros").Object().Value("ufs").Array().Value(0).IsEqual("CE")
	obj.Value("criada_em").IsEqual("2026-12-08T10:00:00Z")
	obj.Value("resumo").IsEqual("Comércio · CE")
	obj.Value("acao").IsEqual("lista")
	e.POST("/api/v1/prospeccao/pesquisas-recentes").WithHeader("Authorization", "Bearer "+token).
		WithJSON(map[string]any{"filtros": map[string]any{"ufs": []string{"CE"}}, "acao": "exportar"}).
		Expect().Status(http.StatusUnprocessableEntity)

	mock.ExpectQuery("FROM prospeccao_pesquisas_recentes WHERE user_id").WithArgs(int64(1), 5).
		WillReturnRows(sqlmock.NewRows([]string{"id", "filtros", "ordem", "total", "total_modo", "resumo", "acao", "pesquisada_em"}).
			AddRow(4, []byte(`{"ufs":["CE"]}`), "relevancia", 321, "exato", "Comércio · CE", "lista", agora).
			AddRow(2, []byte(`{"ufs":["SP"]}`), "recentes", nil, "", "", "previa", agora.Add(-time.Hour)))
	arr := e.GET("/api/v1/prospeccao/pesquisas-recentes").WithHeader("Authorization", "Bearer "+token).
		Expect().Status(http.StatusOK).JSON().Array()
	arr.Length().IsEqual(2)
	arr.Value(0).Object().Value("total").IsEqual(321)
	arr.Value(1).Object().Value("total").IsNull()
	arr.Value(0).Object().Value("criada_em").IsEqual("2026-12-08T10:00:00Z")
	arr.Value(0).Object().Value("acao").IsEqual("lista")
	arr.Value(1).Object().Value("filtros").Object().Value("ufs").Array().Value(0).IsEqual("SP")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
