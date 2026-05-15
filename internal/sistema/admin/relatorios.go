package sistema_admin

import (
	"encoding/json"
	"fmt"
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

func relatoriosPastaAdicionar(w http.ResponseWriter, r *http.Request) error {
	pasta_pai_id := tau.PInt(r, "pasta_pai_id")
	nome := tau.PStr(r, "nome")

	err := db.Execute(r, "insert into sis.pastas (pasta_pai_id, nome) values ($1, $2)", pasta_pai_id, nome)

	if err != nil {
		return tau.Error(w, "Erro ao criar a pasta.", err)
	}

	return tau.Success(w, "Pasta criada.")
}

func relatoriosPastaEditar(w http.ResponseWriter, r *http.Request) error {
	pasta_id := tau.PInt(r, "pasta_id")
	nome := tau.PStr(r, "nome")

	err := db.Execute(r, "update sis.pastas set nome=$1 where id=$2", nome, pasta_id)

	if err != nil {
		return tau.Error(w, "Erro ao alterar a pasta.", err)
	}

	return tau.Success(w, "Pasta alterada.")
}

func relatoriosPastaApagar(w http.ResponseWriter, r *http.Request) error {
	pasta_id := tau.PInt(r, "pasta_id")

	err := db.Execute(r, "delete from sis.pastas where id=$1", pasta_id)
	if err != nil {
		return tau.Error(w, "Erro ao apagar a pasta.", err)
	}
	return tau.Success(w, "Pasta apagada.")
}

func relatoriosCriarFormulario(w http.ResponseWriter, r *http.Request) error {
	dados := map[string]any{}

	var err error
	dados["formatos_relatorio"], err = db.GetAll("select id, nome from sis.formatos_relatorio order by nome")
	if err != nil {
		return tau.Error(w, "Erro ao pegar os formatos dos relatório.", err)
	}

	dados["tipos_relatorio"], err = db.GetAll("select id, nome from sis.tipos_relatorio order by nome")
	if err != nil {
		return tau.Error(w, "Erro ao pegar os tipos de relatório.", err)
	}

	return tau.Data(w, dados)
}

func relatoriosConfiguracoes(w http.ResponseWriter, r *http.Request) error {
	tipos_relatorio_id := tau.PStr(r, "tipos_relatorio_id")
	sql := tau.PStr(r, "sql")

	config := ""

	switch tipos_relatorio_id {
	case "TNS":
		config = `{
			"title_grp": "Título do Agrupamento",
			"title_agg": "Título da Coluna com o Total"
		}`
	case "TND":
		config = `{	
			"title_col": "Título da Coluna",
			"title_lin": "Título da Linha"
		}`
	case "DNS":
		cols, err := db.GetColumnTypes(sql)
		if err != nil {
			config = "Erro ao pegar os tipos de coluna."
		} else {
			config = `{ 
			"columns": %s,
			"group1":"Nome do Campo de Agrupamento"
		}`
			jsonBytes, err := json.Marshal(cols)
			if err != nil {
				config = "Erro ao converter os tipos de coluna para JSON."
			}
			jsonString := string(jsonBytes)

			config = fmt.Sprintf(config, jsonString)
		}
	case "DND":
		cols, err := db.GetColumnTypes(sql)
		if err != nil {
			config = "Erro ao pegar os tipos de coluna."
		} else {
			config = `{ 
			"columns": %s,
			"group1":"Nome do Campo de Agrupamento",
			"group2":"Nome do Segundo Agrupamento"
		}`
			jsonBytes, err := json.Marshal(cols)
			if err != nil {
				config = "Erro ao converter os tipos de coluna para JSON."
			}
			jsonString := string(jsonBytes)

			config = fmt.Sprintf(config, jsonString)
		}
	case "DNL":
		cols, err := db.GetColumnTypes(sql)
		if err != nil {
			config = "Erro ao pegar os tipos de coluna."
		} else {
			config = `{ 
			"columns": %s
		}`
			jsonBytes, err := json.Marshal(cols)
			if err != nil {
				config = "Erro ao converter os tipos de coluna para JSON."
			}
			jsonString := string(jsonBytes)

			config = fmt.Sprintf(config, jsonString)
		}
	case "CUS":
		config = `{
			"url":"URL do Formulário"
		}`
	case "GER":
		cols, err := db.GetColumnTypes(sql)
		if err != nil {
			config = "Erro ao pegar os tipos de coluna."
		} else {
			c := ""
			for i := range cols {
				campo := cols[i]
				if c != "" {
					c += ", "
				}
				c += campo["name"].(string)
			}

			config = `{                
			"sort_1":"%s",
			"sort_2":"%s",
			"filters":"%s",
			"columns":%s
		}`
			jsonBytes, err := json.Marshal(cols)
			if err != nil {
				config = "Erro ao converter os tipos de coluna para JSON."
			}
			jsonString := string(jsonBytes)

			config = fmt.Sprintf(config, c, c, c, jsonString)
		}
	}

	return tau.Data(w, config)
}

func relatoriosCriar(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PInt(r, "auth_user")
	pasta_id := tau.PInt(r, "pasta_id")
	nome := tau.PStr(r, "nome")
	tipo_relatorio_id := tau.PStr(r, "tipo_relatorio_id")
	formato_relatorio_id := tau.PStr(r, "formato_relatorio_id")
	sql := tau.PStr(r, "sql")
	configuracoes := tau.PStr(r, "configuracoes")

	err := db.Execute(r, "insert into sis.relatorios (pasta_id, nome, tipo_relatorio_id, formato_relatorio_id, sql, configuracoes, autor_id) values ($1, $2, $3, $4, $5, $6, $7)",
		pasta_id, nome, tipo_relatorio_id, formato_relatorio_id, sql, configuracoes, usuario_id)
	if err != nil {
		return tau.Error(w, "Erro a cadastrar o relatório.", err)
	}

	return tau.Success(w, "Relatório cadastrado.")
}

func relatoriosEditarFormulario(w http.ResponseWriter, r *http.Request) error {
	relatorio_id := tau.PInt(r, "relatorio_id")

	dados, err := db.GetRow("select id, nome, tipo_relatorio_id, formato_relatorio_id, sql, configuracoes from sis.relatorios where id=$1", relatorio_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar os dados do relatório.", err)
	}

	dados["formatos_relatorio"], err = db.GetAll("select id, nome from sis.formatos_relatorio order by nome")
	if err != nil {
		return tau.Error(w, "Erro ao pegar os formatos dos relatório.", err)
	}

	dados["tipos_relatorio"], err = db.GetAll("select id, nome from sis.tipos_relatorio order by nome")
	if err != nil {
		return tau.Error(w, "Erro ao pegar os tipos de relatório.", err)
	}

	return tau.Data(w, dados)
}

func relatoriosEditar(w http.ResponseWriter, r *http.Request) error {
	relatorio_id := tau.PInt(r, "relatorio_id")
	usuario_id := tau.PInt(r, "auth_user")
	nome := tau.PStr(r, "nome")
	tipo_relatorio_id := tau.PStr(r, "tipo_relatorio_id")
	formato_relatorio_id := tau.PStr(r, "formato_relatorio_id")
	sql := tau.PStr(r, "sql")
	configuracoes := tau.PStr(r, "configuracoes")

	err := db.Execute(r, "update sis.relatorios set nome=$1, tipo_relatorio_id=$2, formato_relatorio_id=$3, sql=$4, configuracoes=$5, autor_id=$6 where id=$7",
		nome, tipo_relatorio_id, formato_relatorio_id, sql, configuracoes, usuario_id, relatorio_id)
	if err != nil {
		return tau.Error(w, "Erro ao alterar o relatório.", err)
	}

	return tau.Success(w, "Relatório alterado.")
}

func relatoriosApagar(w http.ResponseWriter, r *http.Request) error {
	relatorio_id := tau.PInt(r, "relatorio_id")

	err := db.Execute(r, "delete from sis.relatorios where id=$1", relatorio_id)
	if err != nil {
		return tau.Error(w, "Erro ao apagar o relatório.", err)
	}
	return tau.Success(w, "Relatório apagado.")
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
	} else {
		fmt.Println("ERrrrr")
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

			if tipo == "STR" {
				sql = strings.ReplaceAll(sql, "$"+name+"$", "'%"+chave+"%'")
			} else {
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
	tau.Handle("/sistema/admin/relatorios.lista", relatoriosLista)
	tau.Handle("/sistema/admin/relatorios.pastaAdicionar", relatoriosPastaAdicionar)
	tau.Handle("/sistema/admin/relatorios.pastaEditar", relatoriosPastaEditar)
	tau.Handle("/sistema/admin/relatorios.pastaApagar", relatoriosPastaApagar)

	tau.Handle("/sistema/admin/relatorios.criarFormulario", relatoriosCriarFormulario)
	tau.Handle("/sistema/admin/relatorios.criar", relatoriosCriar)
	tau.Handle("/sistema/admin/relatorios.configuracoes", relatoriosConfiguracoes)

	tau.Handle("/sistema/admin/relatorios.editarFormulario", relatoriosEditarFormulario)
	tau.Handle("/sistema/admin/relatorios.editar", relatoriosEditar)
	tau.Handle("/sistema/admin/relatorios.apagar", relatoriosApagar)

	tau.Handle("/sistema/admin/relatorios.executarInformacoes", relatoriosExecutarInformacoes)
	tau.Handle("/sistema/admin/relatorios.executar", relatoriosExecutar)
}
