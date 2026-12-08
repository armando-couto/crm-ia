package busca

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/armando-couto/crm-ia/dados/internal/carga"
	"github.com/armando-couto/crm-ia/dados/internal/geo"
	"github.com/armando-couto/crm-ia/dados/internal/texto"
)

func inteiro(v int) *int { return &v }

// listaInt escreve códigos como literal de array do PostgreSQL.
func listaInt(codigos []int) string {
	partes := make([]string, len(codigos))
	for i, c := range codigos {
		partes[i] = fmt.Sprint(c)
	}
	return "'{" + strings.Join(partes, ",") + "}'::int[]"
}

func TestFiltrosNovosConferemComOSQLDireto(t *testing.T) {
	s := servico(t)
	ctx := context.Background()

	// a amostra tem de exercitar todos os regimes e os dois tipos de e-mail
	for cod := range carga.NomesRegime {
		if contarSQL(t, fmt.Sprintf(`b.regime = %d AND NOT b.pf`, cod)) == 0 {
			t.Fatalf("a amostra não tem empresa com o regime %s", carga.NomesRegime[cod])
		}
	}
	if contarSQL(t, `b.regime IS NULL`) != 0 {
		t.Fatal("toda empresa tem um regime derivado")
	}
	if contarSQL(t, `f.email LIKE '%@webmail.exemplo.invalid'`) == 0 || contarSQL(t, `b.tem_email AND NOT b.email_pessoal`) == 0 {
		t.Fatal("a amostra deveria ter e-mail pessoal e corporativo")
	}
	if contarSQL(t, `b.tem_fixo AND NOT b.tem_celular`) == 0 || contarSQL(t, `b.tem_celular AND NOT b.tem_fixo`) == 0 {
		t.Fatal("a amostra deveria ter só fixo e só celular")
	}

	// uma ficha real de Fortaleza para logradouro + número
	var tipoLog, logradouro, numero string
	if err := poolTeste.QueryRow(ctx, `SELECT f.tipo_logradouro, f.logradouro, f.numero FROM prospec_amostra.base_ativa f
WHERE f.municipio = 1389 AND NOT f.pf AND f.logradouro LIKE '%ACÁCIAS%' AND f.numero <> '' ORDER BY f.id LIMIT 1`).Scan(&tipoLog, &logradouro, &numero); err != nil {
		t.Fatal(err)
	}

	fortaleza30, _ := geo.NoRaio(1389, 30)
	brasilia200, _ := geo.NoRaio(9701, 200)
	grandes := geo.ComHabitantes(inteiro(1_000_000), nil)
	medias := geo.ComHabitantes(inteiro(100_000), inteiro(999_999))
	provedores := "'{" + strings.Join(texto.ProvedoresGratuitos(), ",") + "}'::text[]"

	casos := []struct {
		nome string
		f    Filtros
		onde string
	}{
		{"regime simples", Filtros{UFs: []string{"CE", "SP"}, Regimes: []string{"simples"}}, `b.uf IN ('CE','SP') AND b.regime = 1 AND NOT b.pf`},
		{"regime excluído do simples", Filtros{UFs: []string{"CE", "SP"}, Regimes: []string{"excluido_simples"}}, `b.uf IN ('CE','SP') AND b.regime = 2 AND NOT b.pf`},
		{"regime fora do simples", Filtros{UFs: []string{"CE", "SP"}, Regimes: []string{"fora_simples"}}, `b.uf IN ('CE','SP') AND b.regime = 3 AND NOT b.pf`},
		{"lucro real", Filtros{UFs: []string{"SP"}, Regimes: []string{"lucro_real"}}, `b.uf = 'SP' AND b.regime = 4 AND NOT b.pf`},
		{"lucro presumido", Filtros{UFs: []string{"SP"}, Regimes: []string{"lucro_presumido"}}, `b.uf = 'SP' AND b.regime = 5 AND NOT b.pf`},
		{"lucro arbitrado", Filtros{UFs: []string{"SP", "CE", "RJ"}, Regimes: []string{"lucro_arbitrado"}}, `b.uf IN ('SP','CE','RJ') AND b.regime = 6 AND NOT b.pf`},
		{"imune ou isenta", Filtros{UFs: []string{"SP", "CE"}, Regimes: []string{"imune_isenta"}}, `b.uf IN ('SP','CE') AND b.regime = 7 AND NOT b.pf`},
		{"vários regimes (OU), com repetição e caixa", Filtros{UFs: []string{"CE"}, Regimes: []string{"Lucro_Real", "lucro_presumido", "lucro_real"}}, `b.uf = 'CE' AND b.regime IN (4, 5) AND NOT b.pf`},
		{"regime com pessoa física", Filtros{UFs: []string{"CE"}, Regimes: []string{"simples"}, IncluirPF: true}, `b.uf = 'CE' AND b.regime = 1`},
		{"logradouro sem acento e sem caixa", Filtros{Municipios: []int{1389}, Logradouro: "acacias ficticias"},
			`b.municipio = 1389 AND f.logradouro LIKE 'DAS ACÁCIAS FICTÍCIAS%' AND NOT b.pf`},
		{"logradouro com o tipo", Filtros{Municipios: []int{1389, 7107}, Logradouro: "Avenida São João"},
			`b.municipio IN (1389, 7107) AND f.tipo_logradouro = 'AVENIDA' AND f.logradouro LIKE 'SÃO JOÃO DE EXEMPLO%' AND NOT b.pf`},
		{"logradouro com o tipo abreviado", Filtros{Municipios: []int{1389, 7107}, Logradouro: "Av. São João"},
			`b.municipio IN (1389, 7107) AND f.tipo_logradouro = 'AVENIDA' AND f.logradouro LIKE 'SÃO JOÃO DE EXEMPLO%' AND NOT b.pf`},
		{"logradouro com curinga é literal", Filtros{Municipios: []int{1389}, Logradouro: "RUA_%"}, `false`},
		{"logradouro e número", Filtros{Municipios: []int{1389}, Logradouro: tipoLog + " " + logradouro, Numero: " " + numero + " "},
			fmt.Sprintf(`b.municipio = 1389 AND concat_ws(' ', f.tipo_logradouro, f.logradouro) LIKE '%%%s %s%%' AND btrim(f.numero) = '%s' AND NOT b.pf`, tipoLog, logradouro, numero)},
		{"logradouro com CNAE", Filtros{Cnaes: []int{4721102}, Logradouro: "comercio exemplo"},
			`b.cnae = 4721102 AND f.logradouro LIKE 'DO COMÉRCIO EXEMPLO%' AND NOT b.pf`},
		{"raio de 30 km de Fortaleza", Filtros{RaioKm: f64(30), RaioMunicipio: 1389}, `b.municipio = ANY(` + listaInt(fortaleza30) + `) AND NOT b.pf`},
		{"raio que cruza UF (Brasília, 200 km)", Filtros{RaioKm: f64(200), RaioMunicipio: 9701, ComCelular: true}, `b.municipio = ANY(` + listaInt(brasilia200) + `) AND b.tem_celular AND NOT b.pf`},
		{"raio cruzado com UF de fora", Filtros{UFs: []string{"SP"}, RaioKm: f64(30), RaioMunicipio: 1389}, `false`},
		{"raio cruzado com municípios", Filtros{Municipios: []int{1373, 7107}, RaioKm: f64(30), RaioMunicipio: 1389}, `b.municipio = 1373 AND NOT b.pf`},
		{"raio com nome", Filtros{RaioKm: f64(30), RaioMunicipio: 1389, Nome: "exemplo"}, `b.municipio = ANY(` + listaInt(fortaleza30) + `) AND f.nome_busca LIKE '%EXEMPLO%' AND NOT b.pf`},
		{"habitantes mínimos", Filtros{UFs: []string{"CE", "SP", "RJ", "MG"}, HabitantesMin: inteiro(1_000_000)},
			`b.uf IN ('CE','SP','RJ','MG') AND b.municipio = ANY(` + listaInt(grandes) + `) AND NOT b.pf`},
		{"habitantes em faixa", Filtros{UFs: []string{"CE", "SP"}, HabitantesMin: inteiro(100_000), HabitantesMax: inteiro(999_999)},
			`b.uf IN ('CE','SP') AND b.municipio = ANY(` + listaInt(medias) + `) AND NOT b.pf`},
		{"habitantes: Fortaleza é a única do CE acima de 2 milhões", Filtros{UFs: []string{"CE"}, HabitantesMin: inteiro(2_000_000)}, `b.municipio = 1389 AND NOT b.pf`},
		{"habitantes com raio", Filtros{RaioKm: f64(30), RaioMunicipio: 1389, HabitantesMax: inteiro(1_000_000)},
			`b.municipio = ANY(` + listaInt(fortaleza30) + `) AND b.municipio <> 1389 AND NOT b.pf`},
		{"com fixo (o indefinido conta)", Filtros{UFs: []string{"CE", "SP"}, ComFixo: true},
			`b.uf IN ('CE','SP') AND (f.tipo1 IN ('fixo','indefinido') OR f.tipo2 IN ('fixo','indefinido')) AND NOT b.pf`},
		{"com fixo e celular", Filtros{UFs: []string{"SP"}, ComFixo: true, ComCelular: true},
			`b.uf = 'SP' AND (f.tipo1 IN ('fixo','indefinido') OR f.tipo2 IN ('fixo','indefinido')) AND (f.tipo1 = 'celular' OR f.tipo2 = 'celular') AND NOT b.pf`},
		{"e-mail corporativo", Filtros{UFs: []string{"CE", "SP"}, EmailTipo: "corporativo"},
			`b.uf IN ('CE','SP') AND f.email IS NOT NULL AND NOT split_part(f.email, '@', 2) = ANY(` + provedores + `) AND NOT b.pf`},
		{"e-mail pessoal", Filtros{UFs: []string{"CE", "SP"}, EmailTipo: "Pessoal"},
			`b.uf IN ('CE','SP') AND split_part(f.email, '@', 2) = ANY(` + provedores + `) AND NOT b.pf`},
		{"e-mail: todos", Filtros{UFs: []string{"CE"}, EmailTipo: "todos"}, `b.uf = 'CE' AND NOT b.pf`},
		{"nome de sócio sem acento", Filtros{Municipios: []int{1389, 7107}, SocioNome: "socio exemplo 01"},
			`b.municipio IN (1389, 7107) AND EXISTS (SELECT 1 FROM prospec_amostra.socio s WHERE s.cnpj_basico = f.cnpj_basico AND s.nome LIKE 'Sócio Exemplo 01%') AND NOT b.pf`},
		{"nome de sócio com CNAE", Filtros{CnaePrefixos: []string{"47"}, SocioNome: "EXEMPLO 1"},
			`b.cnae BETWEEN 4700000 AND 4799999 AND EXISTS (SELECT 1 FROM prospec_amostra.socio s WHERE s.cnpj_basico = f.cnpj_basico AND s.nome LIKE '%Exemplo 1%') AND NOT b.pf`},
		{"tudo junto", Filtros{RaioKm: f64(300), RaioMunicipio: 7107, Regimes: []string{"simples", "lucro_presumido"}, ComFixo: true, EmailTipo: "corporativo", HabitantesMin: inteiro(50_000), CapitalMax: f64(1_000_000)},
			`b.municipio = ANY(` + listaInt(interseccao(mustRaio(7107, 300), geo.ComHabitantes(inteiro(50_000), nil))) + `) AND b.regime IN (1, 5) AND b.tem_fixo AND b.tem_email AND NOT b.email_pessoal AND f.capital <= 1000000 AND NOT b.pf`},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			esperado := contarSQL(t, c.onde)
			if esperado == 0 && c.onde != `false` && !strings.Contains(c.nome, "fora") {
				t.Fatalf("caso sem resultado na amostra: %s", c.onde)
			}
			r, err := s.Contar(ctx, c.f)
			if err != nil {
				t.Fatal(err)
			}
			if r.TotalModo != "exato" || r.Total != esperado {
				t.Fatalf("total = %d (%s), SQL direto = %d", r.Total, r.TotalModo, esperado)
			}
			if r.Parciais.ComCelular == nil || *r.Parciais.ComCelular != contarSQL(t, "("+c.onde+") AND b.tem_celular") ||
				*r.Parciais.ComEmail != contarSQL(t, "("+c.onde+") AND b.tem_email") {
				t.Fatalf("parciais não conferem: %+v", r.Parciais)
			}
			// a lista de candidatos traz exatamente o que a contagem conta
			var cnpjs []string
			cursor := ""
			for {
				p, err := s.Candidatos(ctx, c.f, OrdemRelevancia, cursor, 500)
				if err != nil {
					t.Fatal(err)
				}
				cnpjs = append(cnpjs, p.CNPJs...)
				if p.Fim {
					break
				}
				cursor = p.Cursor
			}
			if int64(len(cnpjs)) != esperado {
				t.Fatalf("%d candidatos, contagem %d", len(cnpjs), esperado)
			}
		})
	}
	if len(brasilia200) < 2 || !contem9373(brasilia200) {
		t.Fatalf("o raio de 200 km de Brasília deveria alcançar Goiânia: %v", brasilia200)
	}
}

func contem9373(codigos []int) bool {
	for _, c := range codigos {
		if c == 9373 {
			return true
		}
	}
	return false
}

func mustRaio(centro int, km float64) []int {
	c, _ := geo.NoRaio(centro, km)
	return c
}

func interseccao(a, b []int) []int {
	em := conjunto(b)
	var r []int
	for _, v := range a {
		if em[v] {
			r = append(r, v)
		}
	}
	return r
}

func TestFiltrosNovosInvalidos(t *testing.T) {
	s := servico(t)
	ctx := context.Background()
	casos := map[string]Filtros{
		"regime inválido":                         {UFs: []string{"CE"}, Regimes: []string{"mei"}},
		"numero só vale junto com logradouro":     {Municipios: []int{1389}, Numero: "100"},
		"logradouro precisa de ao menos 3 letras": {Municipios: []int{1389}, Logradouro: "r a"},
		"socio_nome precisa de ao menos 3 letras": {Municipios: []int{1389}, SocioNome: "jo"},
		"exigem municipios":                       {UFs: []string{"CE"}, Logradouro: "rua exemplo"},
		"exigem municipios, raio":                 {UFs: []string{"CE"}, SocioNome: "maria"},
		"raio_km e raio_municipio vão juntos":     {UFs: []string{"CE"}, RaioKm: f64(10)},
		"raio_km deve ficar entre 1 e 300":        {RaioKm: f64(301), RaioMunicipio: 1389},
		"raio_km deve ficar":                      {RaioKm: f64(0.5), RaioMunicipio: 1389},
		"raio_municipio inválido":                 {RaioKm: f64(10), RaioMunicipio: 10000},
		"raio_municipio sem coordenadas":          {RaioKm: f64(10), RaioMunicipio: 9707},
		"habitantes_min passa de habitantes_max":  {UFs: []string{"CE"}, HabitantesMin: inteiro(10), HabitantesMax: inteiro(5)},
		"não podem ser negativos":                 {UFs: []string{"CE"}, HabitantesMin: inteiro(-1)},
		"valor inválido em email_tipo":            {UFs: []string{"CE"}, EmailTipo: "gratuito"},
		"o mínimo passa do máximo":                {UFs: []string{"CE"}, CapitalMin: f64(10), CapitalMax: f64(5)},
		"o mínimo passa":                          {UFs: []string{"CE"}, DividaMin: f64(10), DividaMax: f64(5)},
	}
	for trecho, f := range casos {
		_, err := s.Contar(ctx, f)
		var ef *ErroFiltro
		if !errors.As(err, &ef) || !strings.Contains(ef.Mensagem, trecho) {
			t.Errorf("filtro %+v: esperado erro com %q, veio %v", f, trecho, err)
		}
	}
	// raio sozinho basta como filtro mínimo
	if _, err := s.Contar(ctx, Filtros{RaioKm: f64(10), RaioMunicipio: 1389}); err != nil {
		t.Fatalf("raio sozinho: %v", err)
	}
	// habitantes sozinho não basta
	var ef *ErroFiltro
	if _, err := s.Contar(ctx, Filtros{HabitantesMin: inteiro(1000)}); !errors.As(err, &ef) {
		t.Fatalf("habitantes sozinho deveria ser recusado: %v", err)
	}
	// o cursor de antes dos filtros novos continua valendo: campos vazios não
	// entram na impressão
	if impressao(Filtros{UFs: []string{"CE"}}, OrdemRelevancia) != impressao(Filtros{UFs: []string{"CE"}, Regimes: []string{}}, OrdemRelevancia) {
		t.Fatal("lista vazia mudou a impressão do filtro")
	}
}

// atributos de ordenação de cada CNPJ, na ordem pedida
type atributos struct {
	cnpj             string
	capital          *int64
	razao, municipio string
	uf               string
	codMun           int
}

func lerAtributos(t *testing.T, cnpjs []string) []atributos {
	t.Helper()
	linhas, err := poolTeste.Query(context.Background(), `SELECT f.cnpj, b.capital, f.nome_busca, m.nome_busca, m.uf, m.codigo
FROM unnest($1::text[]) WITH ORDINALITY AS x(cnpj, pos)
JOIN prospec_amostra.base_ativa f ON f.cnpj = x.cnpj
JOIN prospec_amostra.busca b ON b.id = f.id
JOIN prospec_amostra.municipio m ON m.codigo = f.municipio
ORDER BY x.pos`, cnpjs)
	if err != nil {
		t.Fatal(err)
	}
	defer linhas.Close()
	var r []atributos
	for linhas.Next() {
		var a atributos
		if err := linhas.Scan(&a.cnpj, &a.capital, &a.razao, &a.municipio, &a.uf, &a.codMun); err != nil {
			t.Fatal(err)
		}
		r = append(r, a)
	}
	if len(r) != len(cnpjs) {
		t.Fatalf("%d atributos para %d CNPJs", len(r), len(cnpjs))
	}
	return r
}

// menorC compara como COLLATE "C" (bytes).
func menorC(a, b string) bool { return a < b }

func TestOrdensNovasPaginamNaOrdemCerta(t *testing.T) {
	s := servico(t)
	ctx := context.Background()
	filtros := Filtros{UFs: []string{"CE", "PI"}, ComTelefone: true}
	total := contarSQL(t, `b.uf IN ('CE','PI') AND b.tem_fone AND NOT b.pf`)
	if contarSQL(t, `b.uf IN ('CE','PI') AND b.tem_fone AND NOT b.pf AND b.capital IS NULL`) == 0 {
		t.Log("sem empresa sem capital no recorte; os nulos no fim são conferidos só pela chave")
	}
	for _, ordem := range []string{OrdemCapitalAsc, OrdemRazao, OrdemMunicipio} {
		t.Run(ordem, func(t *testing.T) {
			var todos []string
			vistos := map[string]bool{}
			cursor := ""
			for {
				r, err := s.Candidatos(ctx, filtros, ordem, cursor, 60)
				if err != nil {
					t.Fatal(err)
				}
				if r.OrdemAplicada != ordem {
					t.Fatalf("ordem aplicada %s", r.OrdemAplicada)
				}
				for _, c := range r.CNPJs {
					if vistos[c] {
						t.Fatalf("CNPJ repetido entre páginas: %s", c)
					}
					vistos[c] = true
				}
				todos = append(todos, r.CNPJs...)
				if r.Fim {
					break
				}
				cursor = r.Cursor
			}
			if int64(len(todos)) != total || total < 120 {
				t.Fatalf("%d CNPJs; a contagem diz %d", len(todos), total)
			}
			at := lerAtributos(t, todos)
			for i := 1; i < len(at); i++ {
				a, b := at[i-1], at[i]
				switch ordem {
				case OrdemCapitalAsc:
					// do menor para o maior; sem capital no fim
					if a.capital == nil && b.capital != nil || a.capital != nil && b.capital != nil && *a.capital > *b.capital {
						t.Fatalf("capital fora de ordem na posição %d: %v depois de %v", i, b.capital, a.capital)
					}
				case OrdemRazao:
					if menorC(b.razao, a.razao) {
						t.Fatalf("razão fora de ordem na posição %d: %q depois de %q", i, b.razao, a.razao)
					}
				case OrdemMunicipio:
					ka, kb := a.municipio+"\x00"+a.uf+"\x00"+fmt.Sprintf("%04d", a.codMun), b.municipio+"\x00"+b.uf+"\x00"+fmt.Sprintf("%04d", b.codMun)
					if menorC(kb, ka) || ka == kb && menorC(b.razao, a.razao) {
						t.Fatalf("município/razão fora de ordem na posição %d: %s/%s depois de %s/%s", i, b.municipio, b.razao, a.municipio, a.razao)
					}
				}
			}
			if ordem == OrdemMunicipio && (at[0].municipio > at[len(at)-1].municipio || at[0].municipio == at[len(at)-1].municipio) {
				t.Fatalf("município: de %s a %s", at[0].municipio, at[len(at)-1].municipio)
			}
		})
	}
	// capital crescente: os sem capital vão para o fim também no recorte inteiro
	r, err := s.Candidatos(ctx, Filtros{Municipios: []int{1389}, IncluirPF: true}, OrdemCapitalAsc, "", 50)
	if err != nil || r.OrdemAplicada != OrdemCapitalAsc {
		t.Fatalf("%+v %v", r, err)
	}
	at := lerAtributos(t, r.CNPJs)
	if at[0].capital == nil {
		t.Fatal("o primeiro da ordem capital_asc não pode estar sem capital")
	}
}

func TestRegimeNaPreviaENaFicha(t *testing.T) {
	s := servico(t)
	ctx := context.Background()
	p, err := s.Previa(ctx, Filtros{UFs: []string{"SP"}, Regimes: []string{"lucro_real"}}, OrdemRazao, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Itens) == 0 || p.OrdemAplicada != OrdemRazao {
		t.Fatalf("prévia: %+v", p)
	}
	for _, e := range p.Itens {
		if e.Regime == nil || *e.Regime != RegimeLucroReal {
			t.Fatalf("regime na prévia: %+v", e)
		}
	}
	// a ficha traz o regime de cada empresa, igual ao da busca
	var cnpjs []string
	for cod := range carga.NomesRegime {
		var c string
		if err := poolTeste.QueryRow(ctx, `SELECT f.cnpj FROM prospec_amostra.busca b JOIN prospec_amostra.base_ativa f USING (id) WHERE b.regime = $1 ORDER BY f.id LIMIT 1`, cod).Scan(&c); err != nil {
			t.Fatal(err)
		}
		cnpjs = append(cnpjs, c)
	}
	d, err := s.Detalhar(ctx, cnpjs, true)
	if err != nil || len(d.Itens) != len(cnpjs) {
		t.Fatalf("detalhes: %d itens, %v", len(d.Itens), err)
	}
	vistos := map[string]bool{}
	for _, e := range d.Itens {
		var cod int16
		if err := poolTeste.QueryRow(ctx, `SELECT b.regime FROM prospec_amostra.busca b JOIN prospec_amostra.base_ativa f USING (id) WHERE f.cnpj = $1`, e.CNPJ).Scan(&cod); err != nil {
			t.Fatal(err)
		}
		if e.Regime == nil || *e.Regime != carga.NomesRegime[cod] {
			t.Fatalf("regime de %s = %v, esperado %s", e.CNPJ, e.Regime, carga.NomesRegime[cod])
		}
		vistos[*e.Regime] = true
	}
	if len(vistos) != 7 {
		t.Fatalf("regimes vistos nas fichas: %v", vistos)
	}
	if e, err := s.Empresa(ctx, cnpjs[0], true); err != nil || e.Regime == nil {
		t.Fatalf("empresa: %+v %v", e.Regime, err)
	}
	// os nomes do contrato
	for _, nome := range []string{RegimeSimples, RegimeExcluidoSimples, RegimeForaSimples, RegimeLucroReal, RegimeLucroPresumido, RegimeLucroArbitrado, RegimeImuneIsenta} {
		if _, ok := codigoRegime[nome]; !ok {
			t.Fatalf("regime %q sem código", nome)
		}
	}
	if NomeRegime(nil) != nil {
		t.Fatal("sem código, sem regime")
	}
	desconhecido := int16(99)
	if NomeRegime(&desconhecido) != nil {
		t.Fatal("código desconhecido")
	}
}

func TestCatalogoDeMunicipiosComPopulacaoECoordenadas(t *testing.T) {
	s := servico(t)
	ctx := context.Background()
	mun, err := s.CatalogoMunicipios(ctx, "", "", "1389,9701", 0)
	if err != nil || len(mun) != 2 {
		t.Fatalf("%+v %v", mun, err)
	}
	for _, m := range mun {
		ref, _ := geo.Buscar(m.Codigo)
		if m.Habitantes == nil || m.Lat == nil || m.Lon == nil || *m.Habitantes != ref.Habitantes || *m.Lat != ref.Lat || *m.Lon != ref.Lon || *m.Habitantes < 2_000_000 {
			t.Fatalf("município sem população ou coordenadas: %+v", m)
		}
	}
	// sem correspondência (EXTERIOR): null no catálogo
	todos, err := s.CatalogoMunicipios(ctx, "", "exterior", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range todos {
		if m.Codigo == 9707 && (m.Habitantes != nil || m.Lat != nil || m.Lon != nil) {
			t.Fatalf("EXTERIOR com dados: %+v", m)
		}
	}
}

func TestMunicipioProximo(t *testing.T) {
	s := servico(t)
	ctx := context.Background()
	m, err := s.MunicipioProximo(ctx, -3.7275, -38.5275)
	if err != nil || m.Codigo != 1389 || m.Nome != "FORTALEZA" || m.UF != "CE" || m.DistanciaKm > 5 || m.DistanciaKm != math.Round(m.DistanciaKm*10)/10 {
		t.Fatalf("centro de Fortaleza: %+v %v", m, err)
	}
	if m, err := s.MunicipioProximo(ctx, -15.7939, -47.8828); err != nil || m.Codigo != 9701 || m.UF != "DF" {
		t.Fatalf("Brasília: %+v %v", m, err)
	}
	for _, c := range [][2]float64{{91, 0}, {0, -181}, {math.NaN(), 0}, {0, math.Inf(1)}} {
		var ef *ErroFiltro
		if _, err := s.MunicipioProximo(ctx, c[0], c[1]); !errors.As(err, &ef) {
			t.Fatalf("%v deveria ser recusado: %v", c, err)
		}
	}
}

// Esquema construído antes dos filtros novos (sem as colunas e sem
// estrutura no meta): os filtros antigos continuam, os novos e as ordens
// novas são recusados com mensagem clara e o regime sai nulo.
func TestEsquemaAnteriorAosFiltrosNovos(t *testing.T) {
	servico(t)
	ctx := context.Background()
	linhas, err := poolTeste.Query(ctx, `SELECT tablename FROM pg_tables WHERE schemaname = 'prospec_amostra'`)
	if err != nil {
		t.Fatal(err)
	}
	var tabelas []string
	for linhas.Next() {
		var n string
		if err := linhas.Scan(&n); err != nil {
			t.Fatal(err)
		}
		tabelas = append(tabelas, n)
	}
	linhas.Close()
	comandos := []string{`DROP SCHEMA IF EXISTS prospec_legado CASCADE`, `CREATE SCHEMA prospec_legado`}
	for _, n := range tabelas {
		comandos = append(comandos, fmt.Sprintf(`CREATE TABLE prospec_legado.%[1]s AS TABLE prospec_amostra.%[1]s`, n))
	}
	comandos = append(comandos,
		`ALTER TABLE prospec_legado.busca DROP COLUMN regime, DROP COLUMN tem_fixo, DROP COLUMN email_pessoal, DROP COLUMN razao_ordem, DROP COLUMN mun_ordem`,
		`ALTER TABLE prospec_legado.meta DROP COLUMN estrutura, DROP COLUMN referencia_regimes`)
	for _, c := range comandos {
		if _, err := poolTeste.Exec(ctx, c); err != nil {
			t.Fatalf("%s: %v", c, err)
		}
	}
	defer poolTeste.Exec(context.WithoutCancel(ctx), `DROP SCHEMA IF EXISTS prospec_legado CASCADE`) //nolint:errcheck

	s := Novo(poolTeste, "prospec_legado", false)
	antigo := Filtros{UFs: []string{"CE"}, ComCelular: true}
	r, err := s.Contar(ctx, antigo)
	if err != nil || r.Total != contarSQL(t, `b.uf = 'CE' AND b.tem_celular AND NOT b.pf`) {
		t.Fatalf("filtro antigo no esquema anterior: %+v %v", r, err)
	}
	if c, err := s.Candidatos(ctx, antigo, OrdemCapitalAsc, "", 20); err != nil || len(c.CNPJs) != 20 {
		t.Fatalf("capital_asc só usa colunas antigas: %+v %v", c, err)
	}
	for _, f := range []Filtros{
		{UFs: []string{"CE"}, Regimes: []string{"simples"}},
		{Municipios: []int{1389}, Logradouro: "rua exemplo"},
		{RaioKm: f64(10), RaioMunicipio: 1389},
		{UFs: []string{"CE"}, HabitantesMin: inteiro(1)},
		{UFs: []string{"CE"}, ComFixo: true},
		{UFs: []string{"CE"}, EmailTipo: "pessoal"},
		{Municipios: []int{1389}, SocioNome: "exemplo"},
	} {
		var ef *ErroFiltro
		if _, err := s.Contar(ctx, f); !errors.As(err, &ef) || !strings.Contains(ef.Mensagem, "depois da próxima atualização") {
			t.Errorf("%+v: %v", f, err)
		}
	}
	for _, o := range []string{OrdemRazao, OrdemMunicipio} {
		var ef *ErroFiltro
		if _, err := s.Candidatos(ctx, antigo, o, "", 10); !errors.As(err, &ef) {
			t.Errorf("ordem %s no esquema anterior: %v", o, err)
		}
	}
	p, err := s.Previa(ctx, antigo, "", 0)
	if err != nil || len(p.Itens) == 0 || p.Itens[0].Regime != nil {
		t.Fatalf("prévia no esquema anterior: %v", err)
	}
	d, err := s.Detalhar(ctx, []string{p.Itens[0].CNPJ}, false)
	if err != nil || len(d.Itens) != 1 || d.Itens[0].Regime != nil {
		t.Fatalf("ficha no esquema anterior: %+v %v", d, err)
	}
	b, err := s.Situacao(ctx)
	if err != nil || !b.Pronta || b.ReferenciaRegimes != "" {
		t.Fatalf("situação do esquema anterior: %+v %v", b, err)
	}
}

func TestExpandeTipoLogradouro(t *testing.T) {
	for termo, esperado := range map[string]string{
		"AV. SAO JOAO":     "AVENIDA SAO JOAO",
		"AV SAO JOAO":      "AVENIDA SAO JOAO",
		"AV.SAO JOAO":      "AVENIDA SAO JOAO",
		"R. DAS FLORES":    "RUA DAS FLORES",
		"TV. EXEMPLO":      "TRAVESSA EXEMPLO",
		"PCA. DA SE":       "PRACA DA SE",
		"AV.":              "AVENIDA",
		"AVENIDA PAULISTA": "AVENIDA PAULISTA",
		"AVE MARIA":        "AVE MARIA",
		"AV":               "AV",
		"SAO JOAO":         "SAO JOAO",
		"RUA_%":            "RUA_%",
	} {
		if obtido := expandeTipoLogradouro(termo); obtido != esperado {
			t.Errorf("expandeTipoLogradouro(%q) = %q; esperado %q", termo, obtido, esperado)
		}
	}
}
