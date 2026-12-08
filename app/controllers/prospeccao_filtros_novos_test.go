package controllers_test

import (
	"net/http"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/armando-couto/crm-ia/app/controllers"
)

// Pesquisa por filtros ampliada: validação 422 dos campos novos, repasse ao
// painel, auditoria da busca por sócio e o município mais próximo.

func TestProspeccaoFiltrosNovosValidacao(t *testing.T) {
	e, _, _ := newTestApp(t)
	token := adminToken(t)
	p := novaPlataformaDeTeste(t)
	p.responder("/prospeccao/contagem", http.StatusOK, `{"total":3,"total_modo":"exato","parciais":{"com_celular":1,"com_email":1,"com_divida":0}}`)
	p.responder("/prospeccao/previa", http.StatusOK, `{"itens":[{"cnpj":"12345678000195","razao_social":"A","regime":"imune_isenta"}],"ordem_aplicada":"municipio"}`)

	ruins := []map[string]any{
		{"ufs": []string{"CE"}, "regimes": []string{"mei"}},
		{"ufs": []string{"CE"}, "numero": "10"},
		{"ufs": []string{"CE"}, "raio_km": 50},
		{"ufs": []string{"CE"}, "raio_municipio": 1389},
		{"raio_km": 301, "raio_municipio": 1389},
		{"raio_km": 0.5, "raio_municipio": 1389},
		{"ufs": []string{"CE"}, "habitantes_min": 10, "habitantes_max": 5},
		{"ufs": []string{"CE"}, "capital_min": 10, "capital_max": 5},
		{"ufs": []string{"CE"}, "email_tipo": "gratuito"},
		{"ufs": []string{"CE"}, "socio_nome": " ab "},
		{"ufs": []string{"CE"}, "socio_nome": "Maria Silva"},
		{"ufs": []string{"CE"}, "logradouro": "beira mar"},
		{"municipios": []int{1389}, "logradouro": "av"},
	}
	for i, f := range ruins {
		e.POST("/api/v1/prospeccao/contagem").WithHeader("Authorization", "Bearer "+token).
			WithJSON(map[string]any{"filtros": f}).
			Expect().Status(http.StatusUnprocessableEntity).JSON().Object().Value("codigo").IsEqual("filtro_invalido")
		if p.chamadas["/prospeccao/contagem"] != 0 {
			t.Fatalf("filtro inválido %d foi à plataforma", i)
		}
	}

	filtros := map[string]any{"raio_km": 80, "raio_municipio": 1389, "regimes": []string{"LUCRO_PRESUMIDO"},
		"logradouro": " av  beira mar ", "numero": "100", "habitantes_min": 1000, "habitantes_max": 3000000,
		"com_fixo": true, "email_tipo": "corporativo"}
	e.POST("/api/v1/prospeccao/contagem").WithHeader("Authorization", "Bearer "+token).
		WithJSON(map[string]any{"filtros": filtros}).
		Expect().Status(http.StatusOK).JSON().Object().Value("total").IsEqual(3)
	enviado := p.corpos["/prospeccao/contagem"]["filtros"].(map[string]any)
	if enviado["raio_km"] != 80.0 || enviado["raio_municipio"] != 1389.0 || enviado["logradouro"] != "av beira mar" ||
		enviado["regimes"].([]any)[0] != "lucro_presumido" || enviado["com_fixo"] != true || enviado["email_tipo"] != "corporativo" ||
		enviado["habitantes_max"] != 3000000.0 {
		t.Fatalf("filtros repassados ao painel: %v", enviado)
	}

	for _, ordem := range []string{"capital_asc", "municipio", "razao"} {
		obj := e.POST("/api/v1/prospeccao/previa").WithHeader("Authorization", "Bearer "+token).
			WithJSON(map[string]any{"filtros": filtros, "ordem": ordem}).
			Expect().Status(http.StatusOK).JSON().Object()
		obj.Value("itens").Array().Value(0).Object().Value("regime").IsEqual("imune_isenta")
		if p.corpos["/prospeccao/previa"]["ordem"] != ordem {
			t.Fatalf("ordem %s repassada: %v", ordem, p.corpos["/prospeccao/previa"])
		}
	}
}

func TestBuscaPorSocioEhAuditada(t *testing.T) {
	e, mock, _ := newTestApp(t)
	token := adminToken(t)
	controllers.LimparAuditoriaSocio()
	t.Cleanup(controllers.LimparAuditoriaSocio)
	p := novaPlataformaDeTeste(t)
	p.responder("/prospeccao/contagem", http.StatusOK, `{"total":1,"total_modo":"exato","parciais":{"com_celular":0,"com_email":0,"com_divida":0}}`)
	p.responder("/prospeccao/previa", http.StatusOK, `{"itens":[],"ordem_aplicada":"relevancia"}`)

	// Sem socio_nome: nada na trilha.
	mock.ExpectExec("INSERT INTO audit_log").WillReturnResult(sqlmock.NewResult(1, 1))
	e.POST("/api/v1/prospeccao/contagem").WithHeader("Authorization", "Bearer "+token).
		WithJSON(map[string]any{"filtros": map[string]any{"ufs": []string{"CE"}}}).
		Expect().Status(http.StatusOK)
	if mock.ExpectationsWereMet() == nil {
		t.Fatal("busca sem sócio não vai para a auditoria")
	}

	// Com socio_nome: uma entrada "consultar" na contagem (a repetição na
	// janela não grava de novo) e outra na prévia.
	e.POST("/api/v1/prospeccao/contagem").WithHeader("Authorization", "Bearer "+token).
		WithJSON(map[string]any{"filtros": map[string]any{"municipios": []int{1389}, "socio_nome": "Maria Silva"}}).
		Expect().Status(http.StatusOK)
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("busca por sócio deveria ir para a auditoria: %v", err)
	}
	mock.ExpectExec("INSERT INTO audit_log").WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), "consultar", "busca_prospeccao",
		nil, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(2, 1))
	mock.ExpectExec("INSERT INTO audit_log").WillReturnResult(sqlmock.NewResult(3, 1))
	e.POST("/api/v1/prospeccao/contagem").WithHeader("Authorization", "Bearer "+token).
		WithJSON(map[string]any{"filtros": map[string]any{"municipios": []int{1389}, "socio_nome": "MARIA  SILVA"}}).
		Expect().Status(http.StatusOK)
	e.POST("/api/v1/prospeccao/previa").WithHeader("Authorization", "Bearer "+token).
		WithJSON(map[string]any{"filtros": map[string]any{"municipios": []int{1389}, "socio_nome": "Maria Silva"}}).
		Expect().Status(http.StatusOK)
	if err := mock.ExpectationsWereMet(); err == nil {
		t.Fatal("a contagem repetida na janela não deveria gravar de novo")
	}
}

func TestMunicipioProximo(t *testing.T) {
	e, _, _ := newTestApp(t)
	token := adminToken(t)
	p := novaPlataformaDeTeste(t)
	p.responder("/prospeccao/municipios/proximo", http.StatusOK, `{"codigo":1389,"nome":"FORTALEZA","uf":"CE","distancia_km":3.2}`)

	for _, q := range []map[string]string{{}, {"lat": "-3.7"}, {"lat": "x", "lon": "-38.5"}, {"lat": "-91", "lon": "-38.5"}, {"lat": "-3.7", "lon": "190"}} {
		req := e.GET("/api/v1/prospeccao/municipios/proximo").WithHeader("Authorization", "Bearer "+token)
		for k, v := range q {
			req = req.WithQuery(k, v)
		}
		req.Expect().Status(http.StatusUnprocessableEntity).JSON().Object().Value("codigo").IsEqual("filtro_invalido")
	}
	if p.chamadas["/prospeccao/municipios/proximo"] != 0 {
		t.Fatal("coordenada inválida não vai à plataforma")
	}
	obj := e.GET("/api/v1/prospeccao/municipios/proximo").WithQuery("lat", "-3.7319").WithQuery("lon", "-38.5267").
		WithHeader("Authorization", "Bearer "+token).Expect().Status(http.StatusOK).JSON().Object()
	obj.Value("codigo").IsEqual(1389)
	obj.Value("uf").IsEqual("CE")
	obj.Value("distancia_km").IsEqual(3.2)
	if p.consultas["/prospeccao/municipios/proximo"] != "lat=-3.7319&lon=-38.5267" {
		t.Fatalf("consulta repassada: %q", p.consultas["/prospeccao/municipios/proximo"])
	}

	// Base fora do ar: o erro da plataforma chega normalizado.
	p.responder("/prospeccao/municipios/proximo", http.StatusServiceUnavailable, `{"erro":"a base ainda não foi carregada"}`)
	e.GET("/api/v1/prospeccao/municipios/proximo").WithQuery("lat", "-3.7").WithQuery("lon", "-38.5").
		WithHeader("Authorization", "Bearer "+token).Expect().Status(http.StatusServiceUnavailable).
		JSON().Object().Value("codigo").IsEqual("base_em_carga")
}
