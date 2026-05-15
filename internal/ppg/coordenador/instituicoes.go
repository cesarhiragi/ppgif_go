package ppg_coordenador

import (
	"net/http"

	"sagu.hiragi.com/internal/tau/crud"
)

func instituicoesCrud(w http.ResponseWriter, r *http.Request) error {
	crud := crud.Table{
		Pk:   "id",
		Name: "ppg.instituicoes",
		Fields: map[string]crud.Field{
			"id": {
				Type: crud.INT,
				Crud: "RD",
			},
			"nome": {
				Type: crud.STRING,
				Crud: "CRUDF",
			},
			"sigla": {
				Type: crud.STRING,
				Crud: "CRUDF",
			},
			"cnpj": {
				Type: crud.STRING,
				Crud: "CRUD",
			},
			"cidade_id": {
				Type:    crud.FIND,
				Crud:    "CU",
				Sql:     "select c.id as value, (c.nome||'/'||u.sigla) as text from sis.cidades c inner join sis.ufs u on u.id=c.uf_id where unaccent(c.nome) ilike unaccent($1) order by text limit 50",
				SqlText: "select (c.nome||'/'||u.sigla) as text from sis.cidades c inner join sis.ufs u on u.id=c.uf_id where c.id=$1",
			},
			"endereco": {
				Type: crud.STRING,
				Crud: "CRUD",
			},
			"cep": {
				Type: crud.STRING,
				Crud: "CRUD",
			},
			"contatos": {
				Type: crud.STRING,
				Crud: "CRUD",
			},
			"site": {
				Type: crud.STRING,
				Crud: "CRUD",
			},
			"email": {
				Type: crud.STRING,
				Crud: "CRUD",
			},
			"ativa": {
				Type: crud.BOOLEAN,
				Crud: "CRUDF",
			},
		},
	}
	return crud.Run(w, r)
}

func InstituicoesRouters() {
	crud.Handle("CRUDEJ", "/ppg/coordenador/instituicoes", instituicoesCrud)
}
