package sistema_admin

import (
	"net/http"

	"sagu.hiragi.com/internal/tau/crud"
)

func variaveisCrud(w http.ResponseWriter, r *http.Request) error {
	crud := crud.Table{
		Pk:   "id",
		Name: "sis.variaveis",
		Fields: map[string]crud.Field{
			"id": {
				Type: crud.INT,
				Crud: "RD",
			},
			"nome": {
				Type: crud.STRING,
				Crud: "CRUDF",
			},
			"tipo": {
				Type: crud.STRING,
				Crud: "CRUD",
			},
			"descricao": {
				Type: crud.STRING,
				Crud: "CRUD",
			},
			"valor": {
				Type: crud.STRING,
				Crud: "CRUDF",
			},
		},
		SQLUnify: "select id as value, (id||' - '||nome) as text from sis.variaveis where unaccent(nome) ilike unaccent($1) order by text",
		SQLList:  "select {fields} from sis.variaveis where {where}",
	}
	return crud.Run(w, r)
}

func VariaveisRouters() {
	crud.Handle("CRUDEJ", "/sistema/admin/variaveis", variaveisCrud)
}
