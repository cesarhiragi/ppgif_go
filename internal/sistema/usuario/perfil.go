package sistema_usuario

import (
	"database/sql"
	"errors"
	"net/http"

	"sagu.hiragi.com/internal/tau"
	"sagu.hiragi.com/internal/tau/db"
	"sagu.hiragi.com/internal/tau/msg"
)

func perfilGrupos(w http.ResponseWriter, r *http.Request) error {
	usuario := tau.PInt(r, "auth_user")

	rows, err := db.GetAll("select grupo_id from usr.usuarios_grupos where usuario_id=$1", usuario)
	if err != nil {
		return tau.Error(w, msg.ERR_SERVER, err)
	}

	json := []string{}
	for _, value := range rows {
		json = append(json, db.Str(value["grupo_id"]))
	}

	return tau.Data(w, json)
}

func perfilInfo(w http.ResponseWriter, r *http.Request) error {
	usuario := tau.PInt(r, "auth_user")

	acessos, _ := db.GetAll(`select a.id, a.navegador, a.ip, a.data, u.nome as admin from usr.acessos a
	left join usr.usuarios u on u.id=a.admin_id
	where usuario_id=$1 order by id desc limit 5`, usuario)

	avisos, _ := db.GetAll("select id, icone, texto, data from sis.avisos where ativo=true order by id desc limit 5")

	return tau.Data(w, map[string]any{
		"acessos": acessos,
		"avisos":  avisos,
	})
}

func perfilAlterarFoto(w http.ResponseWriter, r *http.Request) error {
	const SEM_FOTO = "sem_foto.png"

	id := tau.PInt(r, "auth_user")
	action := tau.PStr(r, "action")

	var filename string
	var err error

	if action == "B" {
		filename = SEM_FOTO
	} else {
		antiga, _ := db.GetString("select foto from usr.usuarios where id=$1", id)
		if action == "O" {
			return tau.Success(w, antiga)
		}

		if antiga == SEM_FOTO {
			antiga = ""
		}

		f, err := tau.Upload(r, "foto", antiga)
		if err != nil {
			return tau.Error(w, "Erro no upload do arquivo.", err)
		}
		filename = f.Filename
	}

	err = db.Execute(r, "update usr.usuarios set foto=$1 where id=$2", filename, id)
	if err != nil {
		return tau.Error(w, "Erro inesperado.", err)
	}
	return tau.Success(w, filename)
}

func perfilAlterarFormulario(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PInt(r, "auth_user")

	dados, err := db.GetRow("select id, nome, email, celular, cpf from usr.usuarios where id=$1", usuario_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar os dados do usuário.", err)
	}

	return tau.Data(w, dados)
}

func perfilAlterar(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PInt(r, "auth_user")
	nome := tau.PStr(r, "nome")
	email := tau.PStr(r, "email")
	celular := tau.PStr(r, "celular")

	err := db.Execute(r, "update usr.usuarios set nome=$1, email=$2, celular=$3 where id=$4", nome, email, celular, usuario_id)
	if err != nil {
		return tau.Error(w, "Erro ao alterar os dados do usuário.", err)
	}
	return tau.Success(w, "Dados atualizados.")
}

func perfilAcessos(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PInt(r, "auth_user")

	field := tau.PStr(r, "field")
	value := tau.PStr(r, "value")

	paramSql := []any{usuario_id}
	where := ""

	if value != "" {
		switch field {
		case "navegador":
			where = " and unaccent(a.navegador) ilike unaccent($2)"
		case "ip":
			where = " and unaccent(a.ip) ilike unaccent($2)"
		case "admin":
			where = " and unaccent(u.nome) ilike unaccent($2)"
		}
		paramSql = append(paramSql, "%"+value+"%")
	}

	sql := `select {fields} from (
	select a.id, a.navegador, a.ip, a.data, u.nome as admin from usr.acessos a
	left join usr.usuarios u on u.id=a.admin_id
	where usuario_id=$1` + where + `
	) as tbl`

	data, err := tau.ListGrid(r, "id", sql, paramSql, []string{"id", "navegador", "ip", "data", "admin"})
	if err != nil {
		return tau.Error(w, "Erro ao pegar a lista dos seus acessos.", err)
	}
	return tau.Data(w, data)
}

func perfilUsuarios(w http.ResponseWriter, r *http.Request) error {
	chave := tau.PStr(r, "key")

	lista, err := db.GetAll(`select
u.id, u.nome
from usr.usuarios u
where unaccent(u.nome) ilike unaccent($1)
order by u.nome limit 100`, "%"+chave+"%")

	if err != nil {
		return tau.Error(w, "Erro ao pegar a lista de usuários da sua unidade.", err)
	}

	return tau.Data(w, lista)
}

func perfilEnviar(w http.ResponseWriter, r *http.Request) error {
	de_id := tau.PInt(r, "auth_user")
	embrapa_id := tau.PInt(r, "auth_embrapa")
	para_id := tau.PInt(r, "para_id")
	mensagem := tau.PStr(r, "mensagem")
	disponivel := tau.PStr(r, "disponivel")

	err := db.Execute(r, "insert into usr.avisos (de_id, embrapa_id, para_id, disponivel, mensagem) values ($1, $2, $3, $4, $5)", de_id, embrapa_id, para_id, disponivel, mensagem)

	if err != nil {
		return tau.Error(w, "Erro ao inserir o aviso.", err)
	}

	return tau.Success(w, "Aviso inserido.")
}

func usuariosAvisos(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PInt(r, "auth_user")
	embrapa_id := tau.PInt(r, "auth_embrapa")

	dados, err := db.GetRow(`select
a.id, u.nome as emissor, a.mensagem, a.enviado, a.disponivel
from usr.avisos a
inner join usr.usuarios u on u.id=a.de_id
where a.para_id=$1 and a.embrapa_id=$2 and a.visualizado is null
and a.disponivel<now() and a.disponivel >= (now() - interval '10 days')
order by a.disponivel
limit 1`, usuario_id, embrapa_id)
	if err != nil {
		if err == sql.ErrNoRows {
			return tau.Data(w, "")
		}
		return tau.Error(w, "Erro ao pegar os dados dos avisos.", err)
	}
	return tau.Data(w, dados)
}

func usuariosVisualizar(w http.ResponseWriter, r *http.Request) error {
	aviso_id := tau.PInt(r, "aviso_id")
	usuario_id := tau.PInt(r, "auth_user")

	err := db.Execute(r, "update usr.avisos set visualizado=now() where id=$1 and para_id=$2", aviso_id, usuario_id)
	if err != nil {
		return tau.Error(w, "Erro ao atualizar o aviso.", err)
	}
	return tau.Success(w, "Aviso visualizado.")
}

func perfilAvisosRecebidosLista(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PInt(r, "auth_user")
	embrapa_id := tau.PInt(r, "auth_embrapa")

	field := tau.PStr(r, "field")
	value := tau.PStr(r, "value")

	paramSql := []any{usuario_id, embrapa_id}
	where := ""

	switch field {
	case "emissor":
		where = " and unaccent(u.nome) ilike unaccent($3)"
		paramSql = append(paramSql, "%"+value+"%")
	case "mensagem":
		where = " and unaccent(a.mensagem) ilike unaccent($3)"
		paramSql = append(paramSql, "%"+value+"%")
	}

	sql := `select {fields} from (
	select
a.id, u.nome as emissor, a.mensagem, a.enviado, a.visualizado
from usr.avisos a
inner join usr.usuarios u on u.id=a.de_id
where a.para_id=$1 and a.embrapa_id=$2` + where + `
and a.disponivel>(now()::date-7)		
	) as tbl`

	data, err := tau.ListGrid(r, "id", sql, paramSql, []string{"id", "emissor", "mensagem", "enviado", "visualizado"})
	if err != nil {
		return tau.Error(w, "Erro ao pegar a lista de avisos.", err)
	}
	return tau.Data(w, data)
}

func perfilAvisosEnviadosLista(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PInt(r, "auth_user")
	embrapa_id := tau.PInt(r, "auth_embrapa")

	field := tau.PStr(r, "field")
	value := tau.PStr(r, "value")

	paramSql := []any{usuario_id, embrapa_id}
	where := ""

	switch field {
	case "emissor":
		where = " and unaccent(u.nome) ilike unaccent($3)"
		paramSql = append(paramSql, "%"+value+"%")
	case "mensagem":
		where = " and unaccent(a.mensagem) ilike unaccent($3)"
		paramSql = append(paramSql, "%"+value+"%")
	}

	sql := `select {fields} from (
	select
a.id, u.nome as destinatario, a.mensagem, a.enviado, a.visualizado
from usr.avisos a
inner join usr.usuarios u on u.id=a.para_id
where a.de_id=$1 and a.embrapa_id=$2` + where + `) as tbl`

	data, err := tau.ListGrid(r, "id", sql, paramSql, []string{"id", "destinatario", "mensagem", "enviado", "visualizado"})
	if err != nil {
		return tau.Error(w, "Erro ao pegar a lista de avisos.", err)
	}
	return tau.Data(w, data)
}

func perfilAvisosApagar(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PInt(r, "auth_user")
	aviso_id := tau.PInt(r, "aviso_id")

	qtd, err := db.GetInt("select count(*) from usr.avisos a where a.id=$1 and a.de_id=$2 and a.visualizado is null", aviso_id, usuario_id)
	if err != nil {
		return tau.Error(w, "Erro ao verificar se o arquivo pode ser excluído.", err)
	}
	if qtd != 1 {
		return tau.Error(w, "Só é permitido apagar avisos que ainda não foram visualizados.", errors.New("ACESSO NEGADO"))
	}

	err = db.Execute(r, "delete from usr.avisos a where a.id=$1 and a.de_id=$2", aviso_id, usuario_id)
	if err != nil {
		return tau.Error(w, "Erro ao excluir o aviso.", err)
	}
	return tau.Success(w, "Aviso excluído.")
}

func perfilAlterarSenha(w http.ResponseWriter, r *http.Request) error {
	senha := tau.PStr(r, "senha")
	nova := tau.PStr(r, "nova")
	usuario := tau.PInt(r, "auth_user")

	qtd, err := db.GetInt("select count(*) from usr.usuarios where id=$1 and senha=md5($2)", usuario, senha)
	if err != nil {
		return tau.Error(w, "Erro ao tentar verificar a senha atual.", err)
	}
	if qtd != 1 {
		return tau.Error(w, "A senha atual informada está incorreta.", errors.New("SENHA INVALIDA"))
	}

	err = db.Execute(r, "update usr.usuarios set senha_temporaria=null, senha=md5($1) where id=$2", nova, usuario)
	if err != nil {
		return tau.Error(w, "Erro ao alterar a senha.", err)
	}

	return tau.Success(w, "Senha alterada com sucesso.")
}

func PerfilRouters() {
	tau.Handle("/sistema/usuario/perfil.grupos", perfilGrupos)
	tau.Handle("/sistema/usuario/perfil.info", perfilInfo)
	tau.Handle("/sistema/usuario/perfil.alterarSenha", perfilAlterarSenha)
	tau.Handle("/sistema/usuario/perfil.alterarFoto", perfilAlterarFoto)
	tau.Handle("/sistema/usuario/perfil.alterarFormulario", perfilAlterarFormulario)
	tau.Handle("/sistema/usuario/perfil.alterar", perfilAlterar)
	tau.Handle("/sistema/usuario/perfil.acessos", perfilAcessos)
	tau.Handle("/sistema/usuario/perfil.usuarios", perfilUsuarios)
	tau.Handle("/sistema/usuario/perfil.enviar", perfilEnviar)
	tau.Handle("/sistema/usuario/perfil.avisos", usuariosAvisos)
	tau.Handle("/sistema/usuario/perfil.visualizar", usuariosVisualizar)
	tau.Handle("/sistema/usuario/perfil.avisosRecebidosLista", perfilAvisosRecebidosLista)
	tau.Handle("/sistema/usuario/perfil.avisosEnviadosLista", perfilAvisosEnviadosLista)
	tau.Handle("/sistema/usuario/perfil.avisosApagar", perfilAvisosApagar)
}
