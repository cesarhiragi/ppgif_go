package ppg_coordenador

import (
	"net/http"

	"sagu.hiragi.com/internal/tau/crud"
)

func disciplinasCrud(w http.ResponseWriter, r *http.Request) error {
	crud := crud.Table{
		Pk:   "id",
		Name: "ppg.disciplinas",
		Fields: map[string]crud.Field{
			"id": {
				Type: crud.INT,
				Crud: "RD",
			},
			"codigo": {
				Type: crud.STRING,
				Crud: "CRUDF",
			},
			"nome": {
				Type: crud.STRING,
				Crud: "CRUDF",
			},
			"creditos": {
				Type: crud.INT,
				Crud: "CRUD",
			},
			"horas_teorica": {
				Type: crud.INT,
				Crud: "CRUD",
			},
			"horas_pratica": {
				Type: crud.INT,
				Crud: "CRUD",
			},
			"ementa": {
				Type: crud.STRING,
				Crud: "CRUD",
			},
			"bibliografia": {
				Type: crud.STRING,
				Crud: "CRUD",
			},
			"obrigatoria": {
				Type: crud.BOOLEAN,
				Crud: "CRUDF",
			},
			"habilitada": {
				Type: crud.BOOLEAN,
				Crud: "CRUDF",
			},
		},
	}
	return crud.Run(w, r)
}

func DisciplinasRouters() {
	crud.Handle("CRUDEJ", "/ppg/coordenador/disciplinas", disciplinasCrud)
}
