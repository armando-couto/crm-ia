// Package busca responde contagem, prévia, candidatos, ficha e catálogos
// sobre o esquema de serviço construído pela carga.
package busca

import (
	"errors"
	"time"
)

// Ordens aceitas. "base" só aparece em ordem_aplicada: é a ordem física da
// base (id dentro das faixas de UF e município), usada quando o conjunto é
// grande demais para ordenar.
const (
	OrdemRelevancia = "relevancia"
	OrdemRecentes   = "recentes"
	OrdemAntigas    = "antigas"
	OrdemCapital    = "capital_desc"
	OrdemCapitalAsc = "capital_asc"
	OrdemDivida     = "divida_desc"
	OrdemAleatoria  = "aleatoria"
	OrdemMunicipio  = "municipio" // nome do município e depois a razão social
	OrdemRazao      = "razao"     // razão social de A a Z
	OrdemBase       = "base"
)

// Valores de Filtros.Regimes (e de Empresa.Regime).
const (
	RegimeSimples         = "simples"          // optante atual
	RegimeExcluidoSimples = "excluido_simples" // já foi optante e foi excluído
	RegimeForaSimples     = "fora_simples"     // nunca optou
	RegimeLucroReal       = "lucro_real"
	RegimeLucroPresumido  = "lucro_presumido"
	RegimeLucroArbitrado  = "lucro_arbitrado"
	RegimeImuneIsenta     = "imune_isenta"
)

// Valores de Filtros.EmailTipo.
const (
	EmailCorporativo = "corporativo" // domínio fora da lista de provedores gratuitos
	EmailPessoal     = "pessoal"     // Gmail, Hotmail, Outlook, Yahoo, BOL, UOL...
)

// Limites dos filtros de lugar.
const (
	RaioMinimoKm = 1
	RaioMaximoKm = 300
)

// Limites da contagem e da ordenação (variáveis para os testes poderem
// exercitar o teto com a base de amostra).
var (
	// TetoContagem: a contagem com teto para em TetoContagem+1 linhas.
	TetoContagem int64 = 10_000
	// LimiteContagemExata: até este limite superior (dado pelos cubos) a
	// contagem fora dos cubos é feita de forma exata.
	LimiteContagemExata int64 = 1_000_000
	// ConjuntoPequeno: até aqui o serviço aplica a ordem pedida.
	ConjuntoPequeno int64 = 200_000
)

const (
	MaximoPrevia     = 25
	MaximoCandidatos = 5000
	MaximoDetalhes   = 500
	MaximoCNPJs      = 5000
)

var (
	// ErrNaoPronta: ainda não existe esquema de serviço utilizável.
	ErrNaoPronta = errors.New("a base ainda não foi carregada")
	// ErrCursorAntigo: a base foi trocada depois que o cursor foi emitido.
	ErrCursorAntigo = errors.New("a base foi atualizada; refaça a busca")
	// ErrNaoEncontrado: CNPJ fora da base de empresas ativas.
	ErrNaoEncontrado = errors.New("empresa não encontrada na base de empresas ativas")
)

// ErroFiltro é um pedido inválido (HTTP 422).
type ErroFiltro struct{ Mensagem string }

func (e *ErroFiltro) Error() string { return e.Mensagem }

func invalido(m string) error { return &ErroFiltro{Mensagem: m} }

// ErrFiltroAmplo: a consulta estourou o statement_timeout.
var ErrFiltroAmplo = &ErroFiltro{Mensagem: "filtro amplo demais: acrescente cidade ou CNAE"}

// Filtros é o filtro de empresas do contrato.
type Filtros struct {
	UFs                 []string `json:"ufs,omitempty"`
	Municipios          []int    `json:"municipios,omitempty"`
	Cnaes               []int    `json:"cnaes,omitempty"`
	CnaePrefixos        []string `json:"cnae_prefixos,omitempty"`
	CnaeSecundario      bool     `json:"cnae_secundario,omitempty"`
	Portes              []string `json:"portes,omitempty"`
	Naturezas           []int    `json:"naturezas,omitempty"`
	Matriz              string   `json:"matriz,omitempty"`
	Simples             string   `json:"simples,omitempty"`
	MEI                 string   `json:"mei,omitempty"`
	IncluirPF           bool     `json:"incluir_pf,omitempty"`
	AberturaDe          string   `json:"abertura_de,omitempty"`
	AberturaAte         string   `json:"abertura_ate,omitempty"`
	AberturaUltimosDias int      `json:"abertura_ultimos_dias,omitempty"`
	CapitalMin          *float64 `json:"capital_min,omitempty"`
	CapitalMax          *float64 `json:"capital_max,omitempty"`
	ComTelefone         bool     `json:"com_telefone,omitempty"`
	ComCelular          bool     `json:"com_celular,omitempty"`
	ComEmail            bool     `json:"com_email,omitempty"`
	OcultarContador     bool     `json:"ocultar_contador,omitempty"`
	Divida              string   `json:"divida,omitempty"`
	DividaMin           *float64 `json:"divida_min,omitempty"`
	DividaMax           *float64 `json:"divida_max,omitempty"`
	Bairros             []string `json:"bairros,omitempty"`
	CEPs                []string `json:"ceps,omitempty"`
	Nome                string   `json:"nome,omitempty"`
	CNPJs               []string `json:"cnpjs,omitempty"`

	// Regimes: OU entre os valores Regime*.
	Regimes []string `json:"regimes,omitempty"`
	// Logradouro: contém, sem acento e sem caixa, no tipo + logradouro.
	// Numero: igual ao número, só junto com Logradouro.
	Logradouro string `json:"logradouro,omitempty"`
	Numero     string `json:"numero,omitempty"`
	// RaioKm (1 a 300) e RaioMunicipio (código da Receita do centro) vão
	// juntos: municípios cuja sede fica a até RaioKm da sede do centro.
	RaioKm        *float64 `json:"raio_km,omitempty"`
	RaioMunicipio int      `json:"raio_municipio,omitempty"`
	// HabitantesMin e HabitantesMax: população do município (IBGE).
	HabitantesMin *int `json:"habitantes_min,omitempty"`
	HabitantesMax *int `json:"habitantes_max,omitempty"`
	// ComFixo: ao menos um telefone fixo.
	ComFixo bool `json:"com_fixo,omitempty"`
	// EmailTipo: EmailCorporativo ou EmailPessoal.
	EmailTipo string `json:"email_tipo,omitempty"`
	// SocioNome: algum sócio cujo nome contém o texto (sem acento e sem
	// caixa; ao menos 3 letras).
	SocioNome string `json:"socio_nome,omitempty"`
}

// Parciais são os recortes da contagem; nulos quando o total é "teto" (e,
// os novos, também em base construída antes deles).
type Parciais struct {
	ComCelular *int64 `json:"com_celular"`
	ComEmail   *int64 `json:"com_email"`
	ComDivida  *int64 `json:"com_divida"`
	// ComFixo: ao menos um telefone fixo (indefinido conta como fixo).
	ComFixo *int64 `json:"com_fixo"`
	// ComEmailCorporativo: tem e-mail fora dos provedores gratuitos;
	// ComEmailPessoal: e-mail de provedor gratuito.
	ComEmailCorporativo *int64 `json:"com_email_corporativo"`
	ComEmailPessoal     *int64 `json:"com_email_pessoal"`
}

// Contagem é a resposta de POST /v1/empresas/contagem. total_modo "exato":
// total é o número; "teto": a contagem parou em 10.001 e total vale 10.000
// ("mais de 10.000"), com total_limite_superior quando um cubo dá o limite.
type Contagem struct {
	Total               int64    `json:"total"`
	TotalModo           string   `json:"total_modo"`
	TotalLimiteSuperior *int64   `json:"total_limite_superior,omitempty"`
	Parciais            Parciais `json:"parciais"`
}

type Codigo struct {
	Codigo    int    `json:"codigo"`
	Descricao string `json:"descricao"`
}

type Telefone struct {
	Numero        string `json:"numero"`
	Tipo          string `json:"tipo"`
	Compartilhado bool   `json:"compartilhado"`
	Origem        string `json:"origem"`
	Principal     bool   `json:"principal"`
}

type Socio struct {
	Nome          string  `json:"nome"`
	Qualificacao  string  `json:"qualificacao"`
	Desde         *string `json:"desde"`
	Tipo          string  `json:"tipo"`
	Documento     string  `json:"documento"`
	Representante string  `json:"representante,omitempty"`
	// FaixaEtaria é o rótulo da faixa da Receita ("41 a 50 anos"); null
	// para pessoa jurídica, estrangeiro ou base construída antes do campo.
	FaixaEtaria *string `json:"faixa_etaria"`
}

// RegimeAno é um ano declarado na ECF (regimes tributários da Receita).
type RegimeAno struct {
	Ano    int    `json:"ano"`
	Regime string `json:"regime"`
}

// DividaTrimestre é o retrato da dívida ativa do CNPJ num trimestre da PGFN
// carregado (total 0 e inscricoes 0 quando não devia naquele trimestre).
type DividaTrimestre struct {
	Referencia string  `json:"referencia"`
	Total      float64 `json:"total"`
	Inscricoes int     `json:"inscricoes"`
}

// Filial é um estabelecimento ativo da mesma raiz de CNPJ (inclusive o
// próprio e a matriz).
type Filial struct {
	CNPJ         string   `json:"cnpj"`
	NomeFantasia *string  `json:"nome_fantasia"`
	Abertura     *string  `json:"abertura"`
	Municipio    string   `json:"municipio"`
	UF           string   `json:"uf"`
	Matriz       bool     `json:"matriz"`
	Situacao     string   `json:"situacao"`
	DividaTotal  *float64 `json:"divida_total"`
}

type Divida struct {
	Total      float64  `json:"total"`
	Inscricoes int      `json:"inscricoes"`
	EmCobranca float64  `json:"em_cobranca"`
	Regular    float64  `json:"regular"`
	Tipos      []string `json:"tipos"`
	Ajuizada   bool     `json:"ajuizada"`
	MaisAntiga *string  `json:"mais_antiga"`
	Referencia string   `json:"referencia"`
}

type Endereco struct {
	TipoLogradouro  string `json:"tipo_logradouro"`
	Logradouro      string `json:"logradouro"`
	Numero          string `json:"numero"`
	Complemento     string `json:"complemento"`
	Bairro          string `json:"bairro"`
	CEP             string `json:"cep"`
	Municipio       string `json:"municipio"`
	MunicipioCodigo int    `json:"municipio_codigo"`
	UF              string `json:"uf"`
}

// Empresa é a ficha inteira (detalhes e GET /v1/empresas/{cnpj}).
type Empresa struct {
	CNPJ             string     `json:"cnpj"`
	Matriz           bool       `json:"matriz"`
	RazaoSocial      string     `json:"razao_social"`
	NomeFantasia     string     `json:"nome_fantasia"`
	Natureza         Codigo     `json:"natureza"`
	PessoaFisica     bool       `json:"pessoa_fisica"`
	Porte            string     `json:"porte"`
	Capital          *float64   `json:"capital"`
	Abertura         *string    `json:"abertura"`
	Situacao         string     `json:"situacao"`
	SituacaoDesde    *string    `json:"situacao_desde"`
	Simples          bool       `json:"simples"`
	MEI              bool       `json:"mei"`
	Cnae             Codigo     `json:"cnae"`
	CnaesSecundarios []Codigo   `json:"cnaes_secundarios"`
	Endereco         Endereco   `json:"endereco"`
	Telefones        []Telefone `json:"telefones"`
	Email            string     `json:"email"`
	EmailTipo        string     `json:"email_tipo"`
	Socios           []Socio    `json:"socios"`
	Divida           *Divida    `json:"divida"`
	Qualidade        int        `json:"qualidade"`
	Referencia       string     `json:"referencia"`
	Regime           *string    `json:"regime"`

	// Datas do Simples e do MEI (arquivo do Simples da Receita); as do MEI
	// ficam null em base construída antes delas.
	SimplesOpcao    *string `json:"simples_opcao"`
	SimplesExclusao *string `json:"simples_exclusao"`
	MeiOpcao        *string `json:"mei_opcao"`
	MeiExclusao     *string `json:"mei_exclusao"`
	// RegimesHistorico: todos os anos declarados na ECF, do mais antigo ao
	// mais recente.
	RegimesHistorico []RegimeAno `json:"regimes_historico"`
	// DividasHistorico: um item por trimestre da PGFN guardado, do mais
	// antigo ao em uso.
	DividasHistorico []DividaTrimestre `json:"dividas_historico"`
	// Filiais: estabelecimentos ativos da mesma raiz, na ordem do CNPJ (a
	// matriz costuma ser o primeiro), no máximo MaximoFiliais; FiliaisTotal
	// conta todos.
	Filiais      []Filial `json:"filiais"`
	FiliaisTotal int      `json:"filiais_total"`
}

// MaximoFiliais é o número de estabelecimentos da mesma raiz na ficha.
const MaximoFiliais = 50

// Estatisticas é a resposta de GET /v1/estatisticas: os números da base em
// uso e a variação, em porcentagem, contra a base anterior (null quando não
// há base anterior registrada ou ela tinha zero).
type Estatisticas struct {
	EmpresasAtivas    int64      `json:"empresas_ativas"`
	Socios            int64      `json:"socios"`
	EmpresasComDivida int64      `json:"empresas_com_divida"`
	DividaTotal       float64    `json:"divida_total"`
	ReferenciaCNPJ    *string    `json:"referencia_cnpj"`
	ReferenciaPGFN    *string    `json:"referencia_pgfn"`
	ReferenciaRegimes *string    `json:"referencia_regimes"`
	AtualizadaEm      *time.Time `json:"atualizada_em"`
	Variacao          Variacao   `json:"variacao"`
}

// Variacao é a variação percentual de cada número contra a base anterior.
type Variacao struct {
	EmpresasAtivas    *float64 `json:"empresas_ativas"`
	Socios            *float64 `json:"socios"`
	EmpresasComDivida *float64 `json:"empresas_com_divida"`
}

// EmpresaPrevia é a linha da prévia gratuita: sem contato e sem nomes de
// sócios.
type EmpresaPrevia struct {
	CNPJ         string   `json:"cnpj"`
	RazaoSocial  string   `json:"razao_social"`
	NomeFantasia string   `json:"nome_fantasia"`
	Cnae         Codigo   `json:"cnae"`
	Porte        string   `json:"porte"`
	Abertura     *string  `json:"abertura"`
	Capital      *float64 `json:"capital"`
	Municipio    string   `json:"municipio"`
	UF           string   `json:"uf"`
	PessoaFisica bool     `json:"pessoa_fisica"`
	MEI          bool     `json:"mei"`
	TemCelular   bool     `json:"tem_celular"`
	TemTelefone  bool     `json:"tem_telefone"`
	TemEmail     bool     `json:"tem_email"`
	TemDivida    bool     `json:"tem_divida"`
	SociosQtd    int      `json:"socios_qtd"`
	Qualidade    int      `json:"qualidade"`
	Regime       *string  `json:"regime"`
}

// Previa é a resposta de POST /v1/empresas/previa.
type Previa struct {
	Itens         []EmpresaPrevia `json:"itens"`
	Versao        string          `json:"versao"`
	OrdemAplicada string          `json:"ordem_aplicada"`
}

// Candidatos é a resposta de POST /v1/empresas/candidatos.
type Candidatos struct {
	CNPJs         []string `json:"cnpjs"`
	Cursor        string   `json:"cursor"`
	Fim           bool     `json:"fim"`
	Versao        string   `json:"versao"`
	OrdemAplicada string   `json:"ordem_aplicada"`
}

// Detalhes é a resposta de POST /v1/empresas/detalhes.
type Detalhes struct {
	Itens          []Empresa `json:"itens"`
	NaoEncontrados []string  `json:"nao_encontrados"`
}

// Base resume o esquema de serviço em uso (parte de GET /v1/situacao).
type Base struct {
	Pronta         bool   `json:"pronta"`
	Amostra        bool   `json:"amostra"`
	ReferenciaCNPJ string `json:"referencia_cnpj"`
	ReferenciaPGFN string `json:"referencia_pgfn"`
	// ReferenciaRegimes identifica a publicação dos regimes tributários em
	// uso (vazio = ainda sem eles).
	ReferenciaRegimes string     `json:"referencia_regimes"`
	Versao            string     `json:"versao"`
	Empresas          int64      `json:"empresas"`
	Socios            int64      `json:"socios"`
	Devedores         int64      `json:"devedores"`
	AtualizadaEm      *time.Time `json:"atualizada_em"`
	EspacoBytes       int64      `json:"espaco_bytes"`
	UFs               []string   `json:"ufs"`
}

// ItemCnae é um item do catálogo de CNAEs: seção (letra), divisão, grupo,
// classe ou subclasse. Prefixo é o valor que filtra o item em
// filtros.cnae_prefixos ("G", "45", "4711302").
type ItemCnae struct {
	Codigo    string `json:"codigo"`
	Descricao string `json:"descricao"`
	Nivel     string `json:"nivel"`
	Prefixo   string `json:"prefixo"`
}

type ItemMunicipio struct {
	Codigo   int    `json:"codigo"`
	Nome     string `json:"nome"`
	UF       string `json:"uf"`
	Empresas int    `json:"empresas"`
	// população (IBGE) e coordenadas da sede; null sem correspondência
	Habitantes *int     `json:"habitantes"`
	Lat        *float64 `json:"lat"`
	Lon        *float64 `json:"lon"`
}

// MunicipioProximo é a resposta de GET /v1/municipios/proximo.
type MunicipioProximo struct {
	Codigo      int     `json:"codigo"`
	Nome        string  `json:"nome"`
	UF          string  `json:"uf"`
	DistanciaKm float64 `json:"distancia_km"`
}

type ItemNatureza struct {
	Codigo       int    `json:"codigo"`
	Descricao    string `json:"descricao"`
	PessoaFisica bool   `json:"pessoa_fisica"`
}

type ItemUF struct {
	UF       string `json:"uf"`
	Nome     string `json:"nome"`
	Empresas int    `json:"empresas"`
}
