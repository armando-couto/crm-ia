package controllers

import (
	"github.com/armando-couto/crm-ia/app/models"
	"github.com/armando-couto/crm-ia/app/services"
	"github.com/armando-couto/crm-ia/app/utils"

	"github.com/kataras/iris/v12"
)

// -----------------------------------------------------------------------------
// Prospecção: tela inicial (números da base, pesquisas recentes) e página da
// empresa. Tudo com prospecting.view (routes/routes.go).
// -----------------------------------------------------------------------------

// ProspeccaoEstatisticas: GET /prospeccao/estatisticas → números da base
// (empresas ativas, sócios, empresas com dívida, referências, variação).
// Grátis e guardado por 10 minutos no app.
func ProspeccaoEstatisticas(ctx iris.Context) {
	e, err := services.PlataformaEstatisticasComCache(ctx.Request().Context())
	if err != nil {
		prospCtlFalha(ctx, err)
		return
	}
	ctx.JSON(e)
}

// ProspEmpresaPagina é a resposta da página da empresa.
type ProspEmpresaPagina struct {
	Empresa        *models.ProspEmpresa    `json:"empresa"`
	CRM            *models.ProspVinculoCRM `json:"crm"`
	Enriquecimento *models.PerfilContato   `json:"enriquecimento"`
}

// ProspeccaoEmpresa: GET /prospeccao/empresas/{cnpj} → { empresa, crm,
// enriquecimento }.
//
// A ficha vem da rota de ficha avulsa do painel (/prospeccao/cnpj/{cnpj}): é a
// regra que já vale para consultar um CNPJ, grátis na cota de leads e com
// limite por minuto e por dia no painel (pessoa física sai sem contatos e sem
// sócios). Nada novo é cobrado aqui; o app guarda a ficha por 10 minutos para
// não gastar o limite diário a cada reabertura da página. "crm" diz se o CNPJ
// já é empresa ou lead e em que listas está; "enriquecimento" é o último
// perfil do Who Lead gravado num item de lista (nulo se nunca foi
// enriquecido: faturamento, funcionários e redes só existem nele).
func ProspeccaoEmpresa(ctx iris.Context) {
	cnpj := models.NormalizarCNPJ(ctx.Params().Get("cnpj"))
	if !models.CNPJFormatoValido(cnpj) {
		prospCtlInvalido(ctx, "CNPJ inválido")
		return
	}
	empresa, err := services.PlataformaCNPJComCache(ctx.Request().Context(), cnpj)
	if err != nil {
		prospCtlFalha(ctx, err)
		return
	}
	empresa.CompletarColecoes()
	crm, err := models.ProspVinculoCRMPorCNPJ(utils.DB, cnpj)
	if err != nil {
		serverError(ctx, err)
		return
	}
	enriq, err := models.UltimoEnriquecimentoPorCNPJ(utils.DB, cnpj)
	if err != nil {
		serverError(ctx, err)
		return
	}
	ctx.JSON(ProspEmpresaPagina{Empresa: empresa, CRM: crm, Enriquecimento: enriq})
}

// ListProspPesquisasRecentes: GET /prospeccao/pesquisas-recentes → as últimas
// 5 pesquisas de quem chama, da mais nova para a mais antiga.
func ListProspPesquisasRecentes(ctx iris.Context) {
	uid, _ := prospCtlUsuario(ctx)
	out, err := models.ListProspPesquisasRecentes(utils.DB, uid)
	if err != nil {
		serverError(ctx, err)
		return
	}
	ctx.JSON(out)
}

// RegistrarProspPesquisaRecente: POST /prospeccao/pesquisas-recentes
// { filtros, ordem?, resumo?, total?, total_modo?, acao? } → 201 PesquisaRecente. A mesma
// pesquisa repetida só renova o instante e o total; ficam as 5 mais novas.
func RegistrarProspPesquisaRecente(ctx iris.Context) {
	var p models.ProspPesquisaRecente
	if err := ctx.ReadJSON(&p); err != nil {
		badRequest(ctx, "corpo inválido")
		return
	}
	if err := p.Validar(); err != nil {
		prospCtlInvalido(ctx, err.Error())
		return
	}
	uid, _ := prospCtlUsuario(ctx)
	if err := models.RegistrarProspPesquisaRecente(utils.DB, uid, &p); err != nil {
		serverError(ctx, err)
		return
	}
	ctx.StatusCode(iris.StatusCreated)
	ctx.JSON(p)
}
