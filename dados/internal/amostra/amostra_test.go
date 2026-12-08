package amostra

import (
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/armando-couto/crm-ia/dados/internal/carga"
	"github.com/armando-couto/crm-ia/dados/internal/texto"
)

func TestGerarEDeterministicoEFicticio(t *testing.T) {
	a, b := Gerar(), Gerar()
	if !reflect.DeepEqual(a, b) {
		t.Fatal("a amostra tem de ser a mesma a cada geração")
	}
	if len(a.Estabelecimentos) < 2000 || len(a.Estabelecimentos) > 6000 {
		t.Fatalf("esperados alguns milhares de estabelecimentos, há %d", len(a.Estabelecimentos))
	}
	if len(a.Empresas) != Raizes || len(a.Socios) == 0 || len(a.Dividas) == 0 {
		t.Fatalf("empresas=%d sócios=%d dívidas=%d", len(a.Empresas), len(a.Socios), len(a.Dividas))
	}
	celular := regexp.MustCompile(`^[1-9][0-9]900000[0-9]{3}$`)
	fixo := regexp.MustCompile(`^[1-9][0-9]30000[0-9]{3}$`)
	ufs, cnaes, vistos, tipos := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	pessoais := 0
	for _, e := range a.Estabelecimentos {
		cnpj := e[0].(string)
		// raiz na faixa 00.000.0NN e dígitos verificadores válidos
		if !strings.HasPrefix(cnpj, "000000") || !texto.CNPJValido(cnpj) || vistos[cnpj] {
			t.Fatalf("CNPJ fora da regra da amostra: %s", cnpj)
		}
		vistos[cnpj] = true
		ufs[e[16].(string)] = true
		cnaes[e[7].(string)] = true
		for _, i := range []int{22, 24} {
			if f, ok := e[i].(string); ok {
				if tipo := e[i+1].(string); (tipo == texto.Celular && !celular.MatchString(f)) || (tipo == texto.Fixo && !fixo.MatchString(f)) {
					t.Fatalf("telefone fora da faixa fictícia: %s (%s)", f, tipo)
				}
				if !texto.DDDValido(f[:2]) {
					t.Fatalf("DDD inexistente: %s", f)
				}
			}
		}
		if email, ok := e[26].(string); ok && !strings.HasSuffix(email, "@exemplo.invalid") && !strings.HasSuffix(email, "@webmail.exemplo.invalid") {
			t.Fatalf("e-mail fora de @exemplo.invalid: %s", email)
		}
		if email, ok := e[26].(string); ok {
			pessoais += map[bool]int{true: 1}[texto.EmailPessoal(email)]
		}
		tipos[e[9].(string)] = true
	}
	if len(ufs) < 10 || len(cnaes) < 10 {
		t.Fatalf("pouca variedade: %d UFs, %d CNAEs", len(ufs), len(cnaes))
	}
	if pessoais < 50 || len(tipos) < 3 {
		t.Fatalf("a amostra precisa de e-mail pessoal (%d) e de tipos de logradouro (%v)", pessoais, tipos)
	}
	// Simples: optantes e excluídos; regimes: as quatro formas da ECF
	excluidos := 0
	for _, s := range a.Simples {
		if len(s) != len(carga.LeiauteSimples.Colunas) {
			t.Fatalf("linha do Simples fora do leiaute: %v", s)
		}
		if s[1] == "N" && s[4] != nil {
			excluidos++
		}
	}
	regimes := map[string]int{}
	for _, r := range a.Regimes {
		if len(r) != len(carga.ColunasRegimes()) || len(r[0].(string)) != 8 {
			t.Fatalf("regime fora do leiaute: %v", r)
		}
		regimes[r[2].(string)]++
	}
	if excluidos < 5 || len(regimes) != 4 {
		t.Fatalf("excluídos do Simples = %d, regimes = %v", excluidos, regimes)
	}
	for _, s := range a.Socios {
		if !strings.HasPrefix(s[2].(string), "Sócio Exemplo ") || !strings.HasPrefix(s[3].(string), "***") {
			t.Fatalf("sócio fora da regra: %v", s)
		}
		if len(s) != len(carga.LeiauteSocios.Colunas) || carga.FaixaEtaria(s[7].(string)) == nil {
			t.Fatalf("sócio sem faixa etária: %v", s)
		}
	}
	// MEI com data de opção e ex-MEI (desenquadrado) com opção e exclusão
	meis, exMEIs := 0, 0
	for _, s := range a.Simples {
		switch {
		case s[2] == "S" && s[5] != nil && s[6] == nil:
			meis++
		case s[2] == "N" && s[5] != nil && s[6] != nil:
			exMEIs++
		}
	}
	if meis == 0 || exMEIs == 0 {
		t.Fatalf("MEI com data = %d, ex-MEI = %d", meis, exMEIs)
	}
	// regimes em mais de um ano para a mesma raiz (histórico da ficha)
	anos := map[string]map[string]bool{}
	for _, r := range a.Regimes {
		if anos[r[0].(string)] == nil {
			anos[r[0].(string)] = map[string]bool{}
		}
		anos[r[0].(string)][r[1].(string)] = true
	}
	varios := 0
	for _, v := range anos {
		if len(v) >= 3 {
			varios++
		}
	}
	if varios < 10 {
		t.Fatalf("raízes com 3 ou mais anos de ECF = %d", varios)
	}
	// histórico da dívida: só trimestres anteriores ao em uso, com quitadas
	devedores := map[string]bool{}
	for _, d := range a.Dividas {
		devedores[d[0].(string)] = true
	}
	quitadas, refs := 0, map[string]bool{}
	for _, h := range a.DividasHistorico {
		if len(h) != 4 || h[0] == ReferenciaPGFN {
			t.Fatalf("retrato fora da regra: %v", h)
		}
		refs[h[0].(string)] = true
		if !devedores[h[1].(string)] {
			quitadas++
		}
	}
	if len(refs) != len(TrimestresPGFN)-1 || quitadas == 0 {
		t.Fatalf("trimestres anteriores = %v, retratos de dívidas quitadas = %d", refs, quitadas)
	}
}
