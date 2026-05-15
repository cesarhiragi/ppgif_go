package sistema_publico

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"sagu.hiragi.com/internal/tau"
	"sagu.hiragi.com/internal/tau/db"
	"sagu.hiragi.com/internal/tau/msg"
)

func gerarToken(w http.ResponseWriter, r *http.Request) error {
	cpf := tau.PStr(r, "cpf")
	novoToken := tau.PBoo(r, "novoToken")
	senha := tau.PStr(r, "senha")

	row, err := db.GetRow("select id, cpf, nome, email, foto, token, (senha_temporaria=md5($2)) as temporaria from usr.usuarios where cpf=$1 and (senha=md5($2) or senha_temporaria=md5($2)) and ativo=true",
		cpf, senha)
	if err != nil {
		if err == sql.ErrNoRows {
			return tau.Error(w, msg.ERR_PASSWORD, err)
		} else {
			return tau.Error(w, msg.ERR_SERVER, err)
		}
	}

	qtd, err := db.GetInt("select count(*) from usr.usuarios_grupos where usuario_id=$1 and grupo_id='USR'", row["id"])
	if err != nil {
		return tau.Error(w, msg.ERR_SERVER, err)
	}
	if qtd <= 0 {
		return tau.Error(w, "Seu CPF e senha estão corretos, porém você está sem acesso sistema do PPGIF", errors.New("ACESSO NEGADO"))
	}

	var token = db.Str(row["token"])
	var id = db.Int(row["id"])
	if novoToken || token == "" {
		token = fmt.Sprintf("%s@%d@%d", tau.RandString(48), id, 0)
		row["token"] = token
	}
	err = db.Execute(r, "update usr.usuarios set token=$1, ultimo_acesso=now() where id=$2", token, id)
	if err != nil {
		return tau.Error(w, msg.ERR_SERVER, err)
	}

	db.Execute(r, "insert into usr.acessos (usuario_id, navegador, ip) values ($1, $2, $3)", row["id"], r.UserAgent(), tau.GetIP(r))

	return tau.Data(w, row)
}

func cadastrar(w http.ResponseWriter, r *http.Request) error {
	nome := tau.PStr(r, "nome")
	cpf := tau.PStr(r, "cpf")
	celular := tau.PStr(r, "celular")
	email := tau.PStr(r, "email")
	senha := tau.PStr(r, "senha")

	id, err := db.NextSeq("usr.usuarios_id_seq")
	if err != nil {
		return tau.Error(w, msg.ERR_SERVER, err)
	}

	err = db.Execute(r, "insert into usr.usuarios (id, nome, cpf, email, celular, senha) values ($1, $2, $3, $4, $5, md5($6))",
		id, nome, cpf, email, celular, senha)
	if err != nil {
		return tau.Error(w, "Erro ao cadastrar o usuário.", err)
	}

	return tau.Success(w, "Usuário cadastrado com sucesso.")
}

func recuperarSenha(w http.ResponseWriter, r *http.Request) error {
	contato := tau.PStr(r, "contato")
	cpf := tau.PStr(r, "cpf")
	tipo := tau.PStr(r, "tipo")

	id, err := db.GetInt("select id from usr.usuarios where cpf=$1 and (celular=$2 or email=$2)", cpf, contato)
	if err != nil {
		if err == sql.ErrNoRows {
			return tau.Error(w, "Usuário não encontrado.", err)
		}
		return tau.Error(w, msg.ERR_SERVER, err)
	}

	key := tau.RandInt(100000, 999999)
	msg := fmt.Sprintf("Sua senha temporária de acesso ao PPGIF é: %d", key)

	err = db.Execute(r, "update usr.usuarios set senha_temporaria=md5($1) where id=$2", strconv.Itoa(key), id)
	if err != nil {
		return tau.Error(w, "Erro ao criar a senha temporada.", err)
	}

	if tipo == "C" {
		err = tau.SendSMS(contato, msg)
		if err != nil {
			return tau.Error(w, "Erro ao enviar o SMS.", err)
		}
	} else {
		err = tau.SendMail([]string{contato}, "[PPGIF] - Recuperação de Senha", msg, []string{}, []string{})
		if err != nil {
			return tau.Error(w, "Erro ao enviar o E-mail.", err)
		}
	}

	return tau.Success(w, "Senha enviada com sucesso")
}

func alterarSenhaTemporaria(w http.ResponseWriter, r *http.Request) error {
	senha := tau.PStr(r, "senha")
	usuario := tau.PInt(r, "auth_user")

	err := db.Execute(r, "update usr.usuarios set senha_temporaria=null, senha=md5($1) where id=$2", senha, usuario)
	if err != nil {
		return tau.Error(w, "Erro ao alterar a senha.", err)
	}

	return tau.Success(w, "Senha alterada com sucesso.")
}

func AutenticacaoRouters() {
	tau.Handle("/sistema/publico/autenticacao.gerarToken", gerarToken)
	tau.Handle("/sistema/publico/autenticacao.cadastrar", cadastrar)
	tau.Handle("/sistema/publico/autenticacao.recuperarSenha", recuperarSenha)
	tau.Handle("/sistema/publico/autenticacao.alterarSenhaTemporaria", alterarSenhaTemporaria)
}
