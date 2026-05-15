package ppg_coordenador

import (
	"net/http"

	"sagu.hiragi.com/internal/tau"
	"sagu.hiragi.com/internal/tau/crud"
	"sagu.hiragi.com/internal/tau/db"
)

func periodosCrud(w http.ResponseWriter, r *http.Request) error {
	crud := crud.Table{
		Pk:   "id",
		Name: "ppg.periodos",
		Fields: map[string]crud.Field{
			"id": {
				Type: crud.INT,
				Crud: "RD",
			},
			"nome": {
				Type: crud.STRING,
				Crud: "CRUDF",
			},
			"ofertas_inicio": {
				Type: crud.DATE,
				Crud: "CRUD",
			},
			"ofertas_termino": {
				Type: crud.DATE,
				Crud: "CRUD",
			},
			"matricula_inicio": {
				Type: crud.DATE,
				Crud: "CRUD",
			},
			"matricula_termino": {
				Type: crud.DATE,
				Crud: "CRUD",
			},
			"aulas_inicio": {
				Type: crud.DATE,
				Crud: "CRUD",
			},
			"aulas_termino": {
				Type: crud.DATE,
				Crud: "CRUD",
			},
			"ativo": {
				Type: crud.BOOLEAN,
				Crud: "CRUD",
			},
		},
	}
	return crud.Run(w, r)
}

func periodosInformacoes(w http.ResponseWriter, r *http.Request) error {
	periodo_id := tau.PInt(r, "periodo_id")

	dados, err := db.GetRow("select p.id, p.nome, p.aulas_inicio, p.aulas_termino from ppg.periodos p where p.id=$1", periodo_id)
	if err != nil {
		return tau.Error(w, "Erro ao pegar os dados do período.", err)
	}

	return tau.Data(w, dados)
}

func PeriodosRouters() {
	crud.Handle("CRUDEJ", "/ppg/coordenador/periodos", periodosCrud)
	tau.Handle("/ppg/coordenador/periodos.informacoes", periodosInformacoes)
}
