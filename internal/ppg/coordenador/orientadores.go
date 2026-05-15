package ppg_coordenador

import (
	"fmt"
	"net/http"

	"sagu.hiragi.com/internal/tau"
	"sagu.hiragi.com/internal/tau/crud"
)

func orientadoresCrud(w http.ResponseWriter, r *http.Request) error {
	discente_id := tau.PInt(r, "fkey")

	crud := crud.Table{
		Pk:   "id",
		Name: "ppg.orientadores",
		Fields: map[string]crud.Field{
			"id": {
				Type: crud.INT,
				Crud: "RD",
			},
			"orientador": {
				Type: crud.STRING,
				Crud: "RDF",
			},
			"docente_id": {
				Type:    crud.FIND,
				Crud:    "CU",
				SqlText: "select u.nome from ppg.docentes d inner join usr.usuarios u on u.id=d.usuario_id where u.id=$1",
				Sql:     "select u.id as value, u.nome as text from ppg.docentes d inner join usr.usuarios u on u.id=d.usuario_id where d.status_docente_id in ('PER', 'COL') and unaccent(u.nome) ilike unaccent($1) order by u.nome",
			},
			"inicio": {
				Type: crud.STRING,
				Crud: "CRUD",
			},
			"termino": {
				Type:     crud.STRING,
				Crud:     "CRUD",
				Nullable: true,
			},
		},
		SQLList: fmt.Sprintf(`select {fields} from (
		select o.id, u.nome as orientador, o.inicio, o.termino from ppg.orientadores o
		inner join ppg.docentes d on d.id=o.docente_id
		inner join usr.usuarios u on u.id=d.usuario_id
		where o.discente_id=%d) as tbl
		where {where}`, discente_id),
		SQLRetrieve: `select {fields} from (select o.id, u.nome as orientador, o.inicio, o.termino, o.docente_id from ppg.orientadores o
		inner join ppg.docentes d on d.id=o.docente_id
		inner join usr.usuarios u on u.id=d.usuario_id
		where o.id=$1) as tbl`,
		SQLTitle: "select (d.matricula||' - '||u.nome) as text from ppg.discentes d inner join usr.usuarios u on u.id=d.usuario_id where d.id=$1",
		DefaultValues: []crud.DefaultValues{{
			Field: "discente_id",
			Value: discente_id,
		}},
	}
	return crud.Run(w, r)
}

func OrientadoresRouters() {
	crud.Handle("CRUD", "/ppg/coordenador/orientadores", orientadoresCrud)
}
