package main

import (
	"sagu.hiragi.com/configs"
	"sagu.hiragi.com/internal/ppg/caplat"
	ppg_coordenador "sagu.hiragi.com/internal/ppg/coordenador"
	sistema_admin "sagu.hiragi.com/internal/sistema/admin"
	sistema_publico "sagu.hiragi.com/internal/sistema/publico"
	sistema_usuario "sagu.hiragi.com/internal/sistema/usuario"
	"sagu.hiragi.com/internal/tau"
	"sagu.hiragi.com/internal/tau/db"
)

func main() {
	//tau.Welcome("Acesso", "1.0")

	err := configs.Load()
	tau.Console(err == nil, "Lendo as configurações")

	err = db.Connect()
	if err != nil {
		tau.Console(err == nil, "Erro ao conectar com o banco de dados.")
		return
	}
	banco, err := db.GetString("select 'DB: '||version()")
	tau.Console(err == nil, banco)

	sistema_publico.AutenticacaoRouters()

	sistema_usuario.PerfilRouters()
	sistema_usuario.AvisosRouters()
	sistema_usuario.RelatoriosRouters()
	sistema_usuario.EmailsRouters()

	sistema_admin.UsuariosRouters()
	sistema_admin.LogsRouters()
	sistema_admin.ErrosRouters()
	sistema_admin.AcessosRouters()
	sistema_admin.PerguntasRouters()
	sistema_admin.RelatoriosRouters()
	sistema_admin.VariaveisRouters()

	ppg_coordenador.PeriodosRouters()
	ppg_coordenador.DisciplinasRouters()
	ppg_coordenador.DiscentesRouters()
	ppg_coordenador.DocentesRouters()
	ppg_coordenador.InstituicoesRouters()
	ppg_coordenador.OrientadoresRouters()

	caplat.Capturar(10, "curriculo.xml")

	// Roda o servidor
	tau.RunServer()
}
