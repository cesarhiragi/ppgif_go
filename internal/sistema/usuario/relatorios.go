package sistema_usuario

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"sagu.hiragi.com/internal/tau"
	"sagu.hiragi.com/internal/tau/db"
)

func relatoriosLista(w http.ResponseWriter, r *http.Request) error {
	pasta_id := tau.PInt(r, "pasta_id")

	dados, err := db.GetRow("select pasta_pai_id from sis.pastas where id=$1", pasta_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar o ID da pasta pai.", err)
	}

	dados["pastas"], err = db.GetAll(`select p.id, p.nome from sis.pastas p where pasta_pai_id=$1 and id<>1 order by p.nome`, pasta_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar as pastas.", err)
	}

	dados["relatorios"], err = db.GetAll(`select r.id, r.nome, r.formato_relatorio_id from sis.relatorios r where pasta_id=$1 order by r.nome`, pasta_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar os relatórios.", err)
	}

	return tau.Data(w, dados)
}

func relatoriosExecutarInformacoes(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PInt(r, "auth_user")
	embrapa_id := tau.PInt(r, "auth_embrapa")
	relatorio_id := tau.PInt(r, "relatorio_id")

	dados, err := db.GetRow("select id, nome, tipo_relatorio_id, formato_relatorio_id, configuracoes from sis.relatorios where id=$1", relatorio_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar os dados do relatório.", err)
	}

	txt := db.Str(dados["configuracoes"])

	var cfg map[string]any
	err = json.Unmarshal([]byte(txt), &cfg)
	if err != nil {
		return tau.Error(w, "JSON de configuração inválido.", err)
	}

	filters, ok := cfg["filters"].([]any)
	if ok {
		for i := range filters {
			valor := filters[i].(map[string]any)
			tipo := valor["type"].(string)
			if tipo == "OPT" || tipo == "MOP" {
				sql := valor["sql"].(string)
				delete(valor, "sql")

				sql = strings.ReplaceAll(sql, "$usuario$", strconv.Itoa(usuario_id))
				sql = strings.ReplaceAll(sql, "$embrapa$", strconv.Itoa(embrapa_id))
				options, err := db.GetAll(sql)
				if err != nil {
					return tau.Error(w, "Erro ao pegar as opções do filtro "+valor["name"].(string), err)
				}
				valor["options"] = options
			}
		}
	}

	njson, err := json.Marshal(cfg)
	if err != nil {
		return tau.Error(w, "Erro ao construir novamente o JSON de configuração.", err)
	}
	dados["configuracoes"] = string(njson)

	return tau.Data(w, dados)
}

func relatoriosExecutar(w http.ResponseWriter, r *http.Request) error {
	relatorio_id := tau.PInt(r, "relatorio_id")
	embrapa_id := tau.PInt(r, "auth_embrapa")

	info, err := db.GetRow("select id, nome, tipo_relatorio_id, formato_relatorio_id, configuracoes, sql from sis.relatorios where id=$1", relatorio_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar as informações do relatório.", err)
	}

	sql := info["sql"].(string)
	sql = strings.ReplaceAll(sql, "$embrapa_id$", strconv.Itoa(embrapa_id))

	txt := db.Str(info["configuracoes"])
	var cfg map[string]any
	err = json.Unmarshal([]byte(txt), &cfg)
	if err != nil {
		return tau.Error(w, "JSON de configuração inválido.", err)
	}

	filters, ok := cfg["filters"].([]any)
	if ok {
		for i := range filters {
			valor := filters[i].(map[string]any)
			tipo := valor["type"].(string)
			name := valor["name"].(string)

			chave := tau.PStr(r, name)
			chave = strings.ReplaceAll(chave, "'", "")

			switch tipo {
			case "MOP":
				r := strings.NewReplacer(
					"\"", "'",
					"[", "(",
					"]", ")",
				)
				sql = strings.ReplaceAll(sql, "$"+name+"$", r.Replace(chave))
			default:
				sql = strings.ReplaceAll(sql, "$"+name+"$", chave)
			}
		}
	}

	lista, err := db.GetAll(sql)
	if err != nil {
		return tau.Error(w, "Erro ao executar a consulta.", err)
	}

	return tau.Data(w, lista)
}

func RelatoriosRouters() {
	tau.Handle("/sistema/usuario/relatorios.lista", relatoriosLista)
	tau.Handle("/sistema/usuario/relatorios.executarInformacoes", relatoriosExecutarInformacoes)
	tau.Handle("/sistema/usuario/relatorios.executar", relatoriosExecutar)
}
