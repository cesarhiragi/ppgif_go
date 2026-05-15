package ppg_coordenador

import (
	"net/http"

	"sagu.hiragi.com/internal/tau/crud"
)

func docentesCrud(w http.ResponseWriter, r *http.Request) error {
	crud := crud.Table{
		Pk:   "id",
		Name: "ppg.docentes",
		Fields: map[string]crud.Field{
			"id": {
				Type: crud.INT,
				Crud: "RD",
			},
			"nome": {
				Type: crud.STRING,
				Crud: "RDF",
			},
			"usuario_id": {
				Type:    crud.FIND,
				Crud:    "CU",
				SqlText: "select u.nome from usr.usuarios u where u.id=$1",
				Sql:     "select u.id as value, u.nome as text from usr.usuarios u where unaccent(nome) ilike unaccent($1) order by u.nome",
			},
			"instituicao_id": {
				Type: crud.OPTION,
				Crud: "CUF",
				Sql:  "select i.id as value, (i.nome||'-'||i.sigla) as text from ppg.instituicoes i where i.ativa=true order by i.nome desc",
			},
			"periodo_ingresso_id": {
				Type: crud.OPTION,
				Crud: "CUF",
				Sql:  "select p.id as value, p.nome as text from ppg.periodos p order by p.aulas_termino desc",
			},
			"status_docente_id": {
				Type: crud.OPTION,
				Sql:  "select s.id as value, s.nome as text from ppg.status_docente s order by s.nome",
				Crud: "CUF",
			},
			"periodo_ingresso": {
				Type: crud.STRING,
				Crud: "RD",
			},
			"status_docente": {
				Type: crud.STRING,
				Crud: "RD",
			},
		},
		SQLList: `select {fields} from (
		select d.id, u.nome, d.periodo_ingresso_id, d.status_docente_id, p.nome as periodo_ingresso, s.nome as status_docente, d.instituicao_id from ppg.docentes d
		inner join usr.usuarios u on u.id=d.usuario_id
		inner join ppg.status_docente s on s.id=d.status_docente_id
		inner join ppg.periodos p on p.id=d.periodo_ingresso_id
		) as tbl where {where}`,
		SQLRetrieve: `select {fields} from (
		select d.id, u.nome, p.nome as periodo_ingresso, s.nome as status_docente, d.periodo_ingresso_id, d.status_docente_id, d.usuario_id, d.instituicao_id from ppg.docentes d
		inner join usr.usuarios u on u.id=d.usuario_id
		inner join ppg.status_docente s on s.id=d.status_docente_id
		inner join ppg.periodos p on p.id=d.periodo_ingresso_id
		) as tbl where id=$1`,
	}
	return crud.Run(w, r)
}

func DocentesRouters() {
	crud.Handle("CRUDEJ", "/ppg/coordenador/docentes", docentesCrud)
}
