package models_test

import (
	"testing"
	"time"

	"github.com/armando-couto/crm-ia/app/models"
)

// Página da empresa (vínculos com o CRM e último enriquecimento) e pesquisas
// recentes: SQL de verdade, pulam sem CRMIA_TEST_DSN.

func TestVinculoCRMEUltimoEnriquecimento(t *testing.T) {
	db := testDB(t)
	limparProspeccao(t, db)
	ana := usuarioDeTeste(t, db, "ana", true)
	cnpj := cnpjDeTeste(1)

	// CNPJ sem nada no CRM: nulos e lista vazia, sem erro.
	v, err := models.ProspVinculoCRMPorCNPJ(db, cnpj)
	if err != nil || v.CompanyID != nil || v.LeadID != nil || v.Listas == nil || len(v.Listas) != 0 {
		t.Fatalf("CNPJ sem vínculo: %+v %v", v, err)
	}
	if p, err := models.UltimoEnriquecimentoPorCNPJ(db, cnpj); err != nil || p != nil {
		t.Fatalf("sem enriquecimento: %+v %v", p, err)
	}

	velha, _ := novaListaDeTeste(t, db, "Mercados antigos", &ana)
	nova, _ := novaListaDeTeste(t, db, "Mercados novos", &ana)
	outra, _ := novaListaDeTeste(t, db, "Outra cidade", &ana)
	for _, l := range []int64{velha.ID, nova.ID} {
		if _, err := models.InsertProspItens(db, l, itensDeTeste(1)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := models.InsertProspItens(db, outra.ID, itensDeTeste(3)[1:]); err != nil { // sem o CNPJ 1
		t.Fatal(err)
	}
	itemVelho, _ := models.ProspItensPorCNPJ(db, velha.ID, []string{cnpj})
	itemNovo, _ := models.ProspItensPorCNPJ(db, nova.ID, []string{cnpj})
	enriquecer := func(id int64, site string) {
		t.Helper()
		if err := models.UpdateProspItemEnriquecimento(db, id, models.ProspItemEnriquecimento{Estado: models.ItemEnriquecido,
			Provedor: "wholead", Perfil: &models.PerfilContato{Provedor: "wholead", Site: site, FaturamentoFaixa: "R$ 1 a 5 mi",
				Telefones: []models.ProspTelefone{}, Emails: []models.EmailContato{}, Pessoas: []models.PessoaContato{}}}); err != nil {
			t.Fatal(err)
		}
	}
	enriquecer(itemNovo[cnpj], "https://nova.exemplo")
	time.Sleep(5 * time.Millisecond)
	enriquecer(itemVelho[cnpj], "https://velha.exemplo") // o mais recente vale, não a lista mais nova

	empresa := &models.Company{Name: "Mercado Bom", CNPJ: models.FormatarCNPJ(cnpj)}
	if err := models.CreateCompany(db, empresa); err != nil {
		t.Fatal(err)
	}
	fechado := novoLeadDeTeste(t, db, "Mercado Bom (antigo)", func(l *models.Lead) {
		l.CNPJ, l.Estado = cnpj, models.LeadDescartado
	})
	aberto := novoLeadDeTeste(t, db, "Mercado Bom", func(l *models.Lead) { l.CompanyID = &empresa.ID })
	if _, err := db.Exec(`UPDATE leads SET atualizado_em = NOW() - INTERVAL '1 day' WHERE id = $1`, aberto.ID); err != nil {
		t.Fatal(err)
	}

	v, err = models.ProspVinculoCRMPorCNPJ(db, models.FormatarCNPJ(cnpj))
	if err != nil {
		t.Fatal(err)
	}
	if v.CompanyID == nil || *v.CompanyID != empresa.ID {
		t.Fatalf("empresa do CRM: %+v", v)
	}
	if v.LeadID == nil || *v.LeadID != aberto.ID {
		t.Fatalf("lead aberto vem antes do descartado (%d): %+v", fechado.ID, v.LeadID)
	}
	if len(v.Listas) != 2 || v.Listas[0].ID != nova.ID || v.Listas[0].Nome != "Mercados novos" || v.Listas[1].ID != velha.ID {
		t.Fatalf("listas do CNPJ: %+v", v.Listas)
	}
	p, err := models.UltimoEnriquecimentoPorCNPJ(db, cnpj)
	if err != nil || p == nil || p.Site != "https://velha.exemplo" || p.FaturamentoFaixa != "R$ 1 a 5 mi" {
		t.Fatalf("último enriquecimento: %+v %v", p, err)
	}
}

func TestPesquisasRecentesGuardamCincoPorUsuario(t *testing.T) {
	db := testDB(t)
	if _, err := db.Exec(`TRUNCATE prospeccao_pesquisas_recentes RESTART IDENTITY`); err != nil {
		t.Fatal(err)
	}
	ana := usuarioDeTeste(t, db, "ana", true)
	bia := usuarioDeTeste(t, db, "bia", true)

	registrar := func(uid int64, uf string, total int) *models.ProspPesquisaRecente {
		t.Helper()
		p := &models.ProspPesquisaRecente{Filtros: models.ProspFiltros{UFs: []string{uf}}, Total: &total, TotalModo: "exato",
			Resumo: "Empresas · " + uf, Acao: models.PesquisaAcaoLista}
		if err := p.Validar(); err != nil {
			t.Fatal(err)
		}
		if err := models.RegistrarProspPesquisaRecente(db, uid, p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	if l, err := models.ListProspPesquisasRecentes(db, ana); err != nil || l == nil || len(l) != 0 {
		t.Fatalf("sem pesquisas: %+v %v", l, err)
	}
	primeira := registrar(ana, "CE", 10)
	for i, uf := range []string{"SP", "RJ", "MG", "BA", "PE"} {
		registrar(ana, uf, 100+i)
	}
	registrar(bia, "CE", 1)

	l, err := models.ListProspPesquisasRecentes(db, ana)
	if err != nil {
		t.Fatal(err)
	}
	if len(l) != models.MaxPesquisasRecentes || l[0].Filtros.UFs[0] != "PE" || l[4].Filtros.UFs[0] != "SP" || *l[0].Total != 104 ||
		l[0].Resumo != "Empresas · PE" || l[0].Acao != models.PesquisaAcaoLista {
		t.Fatalf("cinco mais novas, da mais nova para a mais antiga: %+v", l)
	}
	for _, p := range l {
		if p.Filtros.UFs[0] == "CE" {
			t.Fatal("a sexta pesquisa mais antiga deveria ter saído")
		}
	}

	// Repetir a pesquisa só renova a linha (sem duplicar) e a põe no topo.
	time.Sleep(5 * time.Millisecond)
	de := registrar(ana, "SP", 777)
	l, _ = models.ListProspPesquisasRecentes(db, ana)
	if len(l) != 5 || l[0].ID != de.ID || l[0].Filtros.UFs[0] != "SP" || *l[0].Total != 777 || l[1].Filtros.UFs[0] != "PE" {
		t.Fatalf("pesquisa repetida: %+v", l)
	}
	if primeira.ID == de.ID {
		t.Fatal("ids diferentes para filtros diferentes")
	}

	// Cada usuário vê só as próprias.
	lb, _ := models.ListProspPesquisasRecentes(db, bia)
	if len(lb) != 1 || lb[0].Filtros.UFs[0] != "CE" || *lb[0].Total != 1 {
		t.Fatalf("pesquisas da outra pessoa: %+v", lb)
	}
}
