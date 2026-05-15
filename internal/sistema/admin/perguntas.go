package sistema_admin

import (
	"database/sql"
	"errors"
	"net/http"

	"sagu.hiragi.com/internal/tau"
	"sagu.hiragi.com/internal/tau/db"
)

func perguntasApagar(w http.ResponseWriter, r *http.Request) error {
	pergunta_id := tau.PInt(r, "pergunta_id")

	if pergunta_id == 1 {
		return tau.Error(w, "Não é possível apagar a primeira pergunta.", errors.New("NAO E POSSIVEL APAGAR A PRIMEIRA PERGUNTA"))
	}

	qtd, err := db.GetInt("select count(*) from sis.perguntas where pergunta_pai_id=$1", pergunta_id)
	if err != nil {
		return tau.Error(w, "Erro ao verificar se a pergunta possui respostas associadas.", err)
	}
	if qtd > 0 {
		return tau.Error(w, "A pergunta possui respostas associadas e não pode ser apagada.", errors.New("PERGUNTA POSSUI RESPOSTAS ASSOCIADAS"))
	}

	err = db.Execute(r, "delete from sis.perguntas where id=$1", pergunta_id)
	if err != nil {
		return tau.Error(w, "Erro ao apagar a pergunta.", err)
	}
	return tau.Success(w, "Pergunta removida.")
}

func perguntasDados(w http.ResponseWriter, r *http.Request) error {
	pergunta_id := tau.PInt(r, "pergunta_id")

	dados, err := db.GetRow(`select p.id, pergunta_pai_id, p.texto, p.texto_resposta, resposta from sis.perguntas p where p.id=$1`, pergunta_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar os dados da pergunta.", err)
	}

	dados["respostas"], err = db.GetAll(`SELECT p.id, p.texto FROM sis.perguntas p
where p.pergunta_pai_id=$1
order by p.ordem, p.texto`, pergunta_id)

	if err != nil && err != sql.ErrNoRows {
		return tau.Error(w, "Erro ao pegar as respostas da pergunta.", err)
	}

	return tau.Data(w, dados)
}

func perguntasItemAdicionar(w http.ResponseWriter, r *http.Request) error {
	pergunta_id := tau.PInt(r, "pergunta_id")
	texto := tau.PStr(r, "texto")

	qtd, err := db.GetInt("select count(*) from sis.perguntas where id=$1 and resposta=false", pergunta_id)
	if err != nil {
		return tau.Error(w, "Erro ao verificar se a resposta já existe.", err)
	}
	if qtd != 1 {
		return tau.Error(w, "Não é possível criar item em uma resposta.", errors.New("ACESSO NEGADO"))
	}

	err = db.Execute(r, "insert into sis.perguntas (pergunta_pai_id, texto) values ($1, $2)", pergunta_id, texto)
	if err != nil {
		return tau.Error(w, "Erro ao criar a nova pergunta", err)
	}

	return tau.Success(w, "Resposta criada com sucesso.")
}

func perguntasItemTexto(w http.ResponseWriter, r *http.Request) error {
	pergunta_id := tau.PInt(r, "pergunta_id")
	texto := tau.PStr(r, "texto")

	err := db.Execute(r, "update sis.perguntas set texto=$1 where id=$2", texto, pergunta_id)
	if err != nil {
		return tau.Error(w, "Erro ao atualizar o item.", err)
	}
	return tau.Success(w, "Item atualizado.")
}

func perguntasRespostaTexto(w http.ResponseWriter, r *http.Request) error {
	pergunta_id := tau.PInt(r, "pergunta_id")
	texto_resposta := tau.PStr(r, "texto_resposta")

	err := db.Execute(r, "update sis.perguntas set texto_resposta=$1, resposta=true where id=$2", texto_resposta, pergunta_id)
	if err != nil {
		return tau.Error(w, "Erro ao atualizar a pergunta.", err)
	}
	return tau.Success(w, "Texto a resposta atualizado.")
}

func PerguntasRouters() {
	tau.Handle("/sistema/admin/perguntas.dados", perguntasDados)
	tau.Handle("/sistema/admin/perguntas.itemAdicionar", perguntasItemAdicionar)
	tau.Handle("/sistema/admin/perguntas.itemTexto", perguntasItemTexto)
	tau.Handle("/sistema/admin/perguntas.respostaTexto", perguntasRespostaTexto)
	tau.Handle("/sistema/admin/perguntas.apagar", perguntasApagar)
}
