package sistema_admin

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"sagu.hiragi.com/internal/tau"
	"sagu.hiragi.com/internal/tau/crud"
	"sagu.hiragi.com/internal/tau/db"
	"sagu.hiragi.com/internal/tau/msg"
)

func usuariosCrud(w http.ResponseWriter, r *http.Request) error {
	crud := crud.Table{
		Pk:   "id",
		Name: "usr.usuarios",
		Fields: map[string]crud.Field{
			"id": {
				Type: crud.INT,
				Crud: "RD",
			},
			"nome": {
				Type: crud.STRING,
				Crud: "CRUDF",
			},
			"cpf": {
				Type: crud.STRING,
				Crud: "CRUDF",
			},
			"email": {
				Type: crud.STRING,
				Crud: "CRUD",
			},
			"celular": {
				Type: crud.STRING,
				Crud: "CRUD",
			},
		},
		SQLUnify: "select id as value, (id||' - '||nome) as text from usr.usuarios where unaccent(nome) ilike unaccent($1) order by text",
		SQLList:  "select {fields} from usr.usuarios where id<>0 and {where}",
	}
	return crud.Run(w, r)
}

func usuariosLogs(w http.ResponseWriter, r *http.Request) error {
	id := tau.PStr(r, "id")
	chave := tau.PStr(r, "chave")

	where := ""
	paramSql := []any{id}

	if chave != "" {
		where = " and unaccent(l.rota) ilike unaccent($2)"
		paramSql = append(paramSql, "%"+chave+"%")
	}

	sql := `select {fields} from (select l.id, l.data, l.rota, l.ip from usr.logs l	
	where l.usuario_id=$1 ` + where + `
	) as tbl`

	data, err := tau.ListGrid(r, "id", sql, paramSql, []string{"id", "data", "ip", "rota"})
	if err == nil {
		tau.Data(w, data)
	}
	return err
}

func usuariosAcessos(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PStr(r, "usuario_id")
	chave := tau.PStr(r, "chave")

	where := ""
	paramSql := []any{usuario_id}

	if chave != "" {
		where = " and unaccent(a.navegador) ilike unaccent($2)"
		paramSql = append(paramSql, "%"+chave+"%")
	}

	sql := `select {fields} from (
		select a.id, a.navegador, a.data, a.ip from usr.acessos	a
		where a.usuario_id=$1` + where + `
	) as tbl`

	data, err := tau.ListGrid(r, "id", sql, paramSql, []string{"id", "data", "ip", "navegador"})
	if err == nil {
		tau.Data(w, data)
	}
	return err
}

func usuariosEntrarComoFormulario(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PInt(r, "usuario_id")

	dados, err := db.GetRow("select id, nome, cpf from usr.usuarios where id=$1", usuario_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar os dados do usuário.", err)
	}

	dados["embrapas"], err = db.GetAll("select id, sigla, nome from sis.embrapas e where e.id in (select embrapa_id from usr.usuarios_grupos where usuario_id=$1 and grupo_id='USR') order by nome", usuario_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar a lista de unidades do usuário.", err)
	}

	return tau.Data(w, dados)
}

func usuariosEntrarComo(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PInt(r, "auth_user")
	senha := tau.PStr(r, "senha")

	entrar_id := tau.PInt(r, "usuario_id")
	embrapa_id := tau.PInt(r, "embrapa_id")

	qtd, err := db.GetInt("select count(*) from usr.usuarios where id=$1 and senha=md5($2)", usuario_id, senha)
	if err != nil {
		return tau.Error(w, "Erro ao validar a sua senha.", err)
	}
	if qtd != 1 {
		return tau.Error(w, "Sua Senha está Incorreta.", err)
	}

	row, err := db.GetRow("select id, cpf, nome, email, foto, (select sigla from sis.embrapas where id=$2) as embrapa from usr.usuarios where id=$1",
		entrar_id, embrapa_id)
	if err != nil {
		if err == sql.ErrNoRows {
			return tau.Error(w, msg.ERR_PASSWORD, err)
		} else {
			return tau.Error(w, msg.ERR_SERVER, err)
		}
	}

	qtd, err = db.GetInt("select count(*) from usr.usuarios_grupos where usuario_id=$1 and embrapa_id=$2 and grupo_id='USR'", entrar_id, embrapa_id)
	if err != nil {
		return tau.Error(w, msg.ERR_SERVER, err)
	}
	if qtd <= 0 {
		return tau.Error(w, "Este usuário não tem nenhuma permissão nesta unidade.", errors.New("USUÁRIO SEM PERMISSÃO"))
	}

	token := fmt.Sprintf("%s@%d@%d@%d", tau.RandString(48), entrar_id, embrapa_id, usuario_id)
	row["token"] = token

	err = db.Execute(r, "update usr.usuarios set token=$1, ultimo_acesso=now() where id=$2", token, entrar_id)
	if err != nil {
		return tau.Error(w, "Erro a setar o novo token.", err)
	}

	db.Execute(r, "insert into usr.acessos (embrapa_id, usuario_id, navegador, ip, admin_id) values ($1, $2, $3, $4, $5)", embrapa_id, entrar_id, r.UserAgent(), tau.GetIP(r), usuario_id)

	return tau.Data(w, row)
}

func usuariosAlterarSenhaFormulario(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PInt(r, "usuario_id")

	dados, err := db.GetRow("select id, nome, cpf from usr.usuarios where id=$1", usuario_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar os dados do usuário.", err)
	}

	return tau.Data(w, dados)
}

func usuariosAlterarSenha(w http.ResponseWriter, r *http.Request) error {
	usuario_id := tau.PInt(r, "auth_user")

	senha_administrador := tau.PStr(r, "senha_administrador")
	senha_nova := tau.PStr(r, "senha_nova")
	usuario := tau.PInt(r, "usuario_id")
	senha_temporaria := tau.PBoo(r, "senha_temporaria")

	qtd, err := db.GetInt("select count(*) from usr.usuarios where id=$1 and senha=md5($2)", usuario_id, senha_administrador)
	if err != nil {
		return tau.Error(w, "Erro ao validar a sua senha.", err)
	}
	if qtd != 1 {
		return tau.Error(w, "Sua senha está incorreta.", err)
	}

	var sql string
	if senha_temporaria {
		sql = "update usr.usuarios set senha_temporaria=md5($1) where id=$2"
	} else {
		sql = "update usr.usuarios set senha=md5($1) where id=$2"
	}
	err = db.Execute(r, sql, senha_nova, usuario)
	if err != nil {
		return tau.Error(w, "Erro ao alterar a senha.", err)
	}

	return tau.Success(w, "Senha alterada.")
}

func usuariosGruposFormulario(w http.ResponseWriter, r *http.Request) error {
	id := tau.PInt(r, "id")

	rows, err := db.GetAll(`select
	g.id, g.nome, (a.id is not null) as membro
	from usr.grupos g
	left join usr.usuarios_grupos a on a.grupo_id=g.id and a.usuario_id=$1
	where g.id not in ('PUB')
	order by g.nome`, id)

	if err != nil {
		return tau.Error(w, msg.ERR_SERVER, err)
	}
	return tau.Data(w, rows)
}

func usuariosGrupos(w http.ResponseWriter, r *http.Request) error {
	id := tau.PInt(r, "id")
	grupos := tau.PSliceStr(r, "grupos")

	err := db.Execute(r, "delete from usr.usuarios_grupos where usuario_id=$1", id)
	if err != nil {
		return tau.Error(w, "Erro ao remover os antigos grupos", err)
	}

	sqlTxt := ""
	param := []any{id}
	for i, grupo := range grupos {
		if sqlTxt != "" {
			sqlTxt += ","
		}
		sqlTxt += fmt.Sprintf("($1, $%d)", i+2)
		param = append(param, grupo)
	}

	if sqlTxt != "" {
		err = db.Execute(r, fmt.Sprintf("insert into usr.usuarios_grupos (usuario_id, grupo_id) values %s", sqlTxt), param...)
		if err != nil {
			return tau.Error(w, "Erro ao inserir os novos grupos", err)
		}
	}

	return tau.Success(w, "Unidades atualizadas.")
}

func UsuariosRouters() {
	crud.Handle("CRUDEJ", "/sistema/admin/usuarios", usuariosCrud)
	tau.Handle("/sistema/admin/usuarios.logs", usuariosLogs)
	tau.Handle("/sistema/admin/usuarios.acessos", usuariosAcessos)
	tau.Handle("/sistema/admin/usuarios.entrarComoFormulario", usuariosEntrarComoFormulario)
	tau.Handle("/sistema/admin/usuarios.entrarComo", usuariosEntrarComo)
	tau.Handle("/sistema/admin/usuarios.alterarSenhaFormulario", usuariosAlterarSenhaFormulario)
	tau.Handle("/sistema/admin/usuarios.alterarSenha", usuariosAlterarSenha)

	tau.Handle("/sistema/admin/usuarios.gruposFormulario", usuariosGruposFormulario)
	tau.Handle("/sistema/admin/usuarios.grupos", usuariosGrupos)
}
